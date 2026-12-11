// Package deploy meng-clone repository GitHub, membangun image Docker dari
// Dockerfile di root repo, lalu menjalankannya sebagai container yang hanya
// dapat diakses dari 127.0.0.1 (pasang reverse proxy untuk akses publik).
//
// Semua perintah dijalankan tanpa shell, dengan argumen terpisah yang sudah
// divalidasi.
package deploy

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	repositoryRegex = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]{0,38}/[A-Za-z0-9_.-]{1,100}$`)
	branchRegex     = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/-]{0,99}$`)
	projectIDRegex  = regexp.MustCompile(`^[a-f0-9]{8}$`)
	memoryRegex     = regexp.MustCompile(`^[1-9][0-9]{0,5}[mg]$`)
	cpusRegex       = regexp.MustCompile(`^[0-9]{1,2}(\.[0-9]{1,2})?$`)
)

type Options struct {
	DataDir string // folder data aplikasi (build sementara dan log)
	Memory  string // batas RAM container, contoh "512m"
	CPUs    string // batas CPU container, contoh "1"
}

// Validate memastikan opsi aman dipakai sebagai argumen docker.
func (o Options) Validate() error {
	if o.DataDir == "" {
		return errors.New("DataDir kosong")
	}
	if !memoryRegex.MatchString(o.Memory) {
		return fmt.Errorf("DEPLOY_MEMORY %q tidak valid (contoh: 512m atau 1g)", o.Memory)
	}
	if !cpusRegex.MatchString(o.CPUs) {
		return fmt.Errorf("DEPLOY_CPUS %q tidak valid (contoh: 1 atau 0.5)", o.CPUs)
	}

	return nil
}

type Request struct {
	ProjectID     string
	DeployID      string
	Repository    string // "owner/nama"
	Branch        string
	Token         string // installation token (hanya izin baca)
	ContainerPort int
	HostPort      int
}

func (r Request) validate() error {
	switch {
	case !projectIDRegex.MatchString(r.ProjectID):
		return errors.New("ID project tidak valid")
	case !projectIDRegex.MatchString(r.DeployID):
		return errors.New("ID deploy tidak valid")
	case !repositoryRegex.MatchString(r.Repository) || strings.HasSuffix(r.Repository, "/.") || strings.HasSuffix(r.Repository, "/.."):
		return errors.New("nama repository tidak valid")
	case !branchRegex.MatchString(r.Branch) || strings.Contains(r.Branch, ".."):
		return errors.New("nama branch tidak valid")
	case r.ContainerPort < 1 || r.ContainerPort > 65535:
		return errors.New("port container harus 1-65535")
	case r.HostPort < 1024 || r.HostPort > 65535:
		return errors.New("port host tidak valid")
	case r.Token == "":
		return errors.New("token GitHub kosong")
	}

	return nil
}

type Result struct {
	Commit string
}

// Tools memastikan git dan docker tersedia.
func Tools() error {
	for _, tool := range []string{"git", "docker"} {
		if _, err := exec.LookPath(tool); err != nil {
			return fmt.Errorf("%s tidak ditemukan di server; pasang dulu lalu coba lagi", tool)
		}
	}

	return nil
}

func ContainerName(projectID string) string {
	return "usetovps-" + projectID
}

func imageRepo(projectID string) string {
	return "usetovps/" + projectID
}

// Run menjalankan satu deploy penuh. Log ditulis ke logWriter (token disamarkan).
func Run(ctx context.Context, opts Options, req Request, logWriter io.Writer) (Result, error) {
	var result Result

	if err := opts.Validate(); err != nil {
		return result, err
	}
	if err := req.validate(); err != nil {
		return result, err
	}
	if err := Tools(); err != nil {
		return result, err
	}

	log := newRedactor(logWriter, req.Token, basicAuthValue(req.Token))
	defer log.Flush()

	workDir := filepath.Join(opts.DataDir, "builds", req.ProjectID, req.DeployID)
	if err := os.MkdirAll(workDir, 0o700); err != nil {
		return result, fmt.Errorf("gagal membuat folder build: %w", err)
	}
	defer os.RemoveAll(workDir)

	sourceDir := filepath.Join(workDir, "src")

	logf(log, "==> Clone %s (branch %s)", req.Repository, req.Branch)
	if err := gitClone(ctx, log, workDir, sourceDir, req); err != nil {
		return result, fmt.Errorf("git clone gagal: %w", err)
	}

	commit, err := output(ctx, workDir, nil, "git", "-C", sourceDir, "rev-parse", "HEAD")
	if err != nil {
		return result, fmt.Errorf("gagal membaca commit: %w", err)
	}
	result.Commit = strings.TrimSpace(commit)
	logf(log, "Commit: %s", result.Commit)

	_ = os.RemoveAll(filepath.Join(sourceDir, ".git"))

	dockerfile := filepath.Join(sourceDir, "Dockerfile")
	info, err := os.Lstat(dockerfile)
	if err != nil || !info.Mode().IsRegular() {
		return result, errors.New("repository tidak punya file Dockerfile di root (atau bukan file biasa)")
	}

	image := imageRepo(req.ProjectID) + ":" + req.DeployID

	logf(log, "==> Build image %s", image)
	if err := execute(ctx, log, workDir, nil, "docker", "build",
		"--label", "usetovps.project="+req.ProjectID,
		"-t", image,
		"-f", dockerfile,
		sourceDir,
	); err != nil {
		return result, fmt.Errorf("docker build gagal: %w", err)
	}

	name := ContainerName(req.ProjectID)
	previousImage, _ := output(ctx, workDir, nil, "docker", "inspect", "-f", "{{.Config.Image}}", name)
	previousImage = strings.TrimSpace(previousImage)

	logf(log, "==> Ganti container %s", name)
	_ = execute(ctx, io.Discard, workDir, nil, "docker", "rm", "-f", name)

	if err := startContainer(ctx, log, opts, workDir, name, image, req); err != nil {
		rollback(ctx, log, opts, workDir, name, previousImage, req)
		return result, fmt.Errorf("gagal menjalankan container: %w", err)
	}

	logf(log, "==> Memeriksa container")
	if err := waitHealthy(ctx, workDir, name); err != nil {
		tail, _ := output(ctx, workDir, nil, "docker", "logs", "--tail", "40", name)
		logf(log, "Log container:\n%s", tail)
		_ = execute(ctx, io.Discard, workDir, nil, "docker", "rm", "-f", name)
		rollback(ctx, log, opts, workDir, name, previousImage, req)
		return result, fmt.Errorf("container tidak berjalan stabil: %w", err)
	}

	pruneImages(ctx, workDir, req.ProjectID)

	logf(log, "==> Selesai. Aplikasi berjalan di 127.0.0.1:%d", req.HostPort)

	return result, nil
}

// Remove menghapus container dan image milik project (best effort).
func Remove(ctx context.Context, projectID string) error {
	if !projectIDRegex.MatchString(projectID) {
		return errors.New("ID project tidak valid")
	}
	if _, err := exec.LookPath("docker"); err != nil {
		return nil
	}

	var problems []string

	if err := execute(ctx, io.Discard, "", nil, "docker", "rm", "-f", ContainerName(projectID)); err != nil {
		problems = append(problems, err.Error())
	}

	images, _ := output(ctx, "", nil, "docker", "image", "ls", "--filter", "label=usetovps.project="+projectID, "--format", "{{.ID}}")
	for _, id := range strings.Fields(images) {
		if err := execute(ctx, io.Discard, "", nil, "docker", "rmi", "-f", id); err != nil {
			problems = append(problems, err.Error())
		}
	}

	if len(problems) > 0 {
		return errors.New(strings.Join(problems, "; "))
	}

	return nil
}

func gitClone(ctx context.Context, log io.Writer, workDir, sourceDir string, req Request) error {
	// Token dikirim lewat environment (bukan argumen/URL) agar tidak muncul
	// di daftar proses maupun di .git/config.
	env := []string{
		"GIT_TERMINAL_PROMPT=0",
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_CONFIG_COUNT=1",
		"GIT_CONFIG_KEY_0=http.extraheader",
		"GIT_CONFIG_VALUE_0=Authorization: Basic " + basicAuthValue(req.Token),
	}

	return execute(ctx, log, workDir, env, "git", "clone",
		"--depth", "1",
		"--branch", req.Branch,
		"--",
		"https://github.com/"+req.Repository+".git",
		sourceDir,
	)
}

func startContainer(ctx context.Context, log io.Writer, opts Options, workDir, name, image string, req Request) error {
	return execute(ctx, log, workDir, nil, "docker", "run", "-d",
		"--name", name,
		"--restart", "unless-stopped",
		"--memory", opts.Memory,
		"--cpus", opts.CPUs,
		"--pids-limit", "512",
		"--security-opt", "no-new-privileges",
		"--log-opt", "max-size=10m",
		"--log-opt", "max-file=3",
		"--label", "usetovps.project="+req.ProjectID,
		"-p", "127.0.0.1:"+strconv.Itoa(req.HostPort)+":"+strconv.Itoa(req.ContainerPort),
		image,
	)
}

func rollback(ctx context.Context, log io.Writer, opts Options, workDir, name, previousImage string, req Request) {
	if previousImage == "" {
		return
	}

	logf(log, "==> Rollback ke image sebelumnya: %s", previousImage)

	_ = execute(ctx, io.Discard, workDir, nil, "docker", "rm", "-f", name)
	if err := startContainer(ctx, log, opts, workDir, name, previousImage, req); err != nil {
		logf(log, "Rollback gagal: %v", err)
		return
	}

	logf(log, "Rollback berhasil; versi lama berjalan kembali.")
}

// healthWindow adalah lama container dipantau setelah start.
var healthWindow = 6 * time.Second

// waitHealthy memastikan container tetap berjalan (tidak crash-loop) selama
// beberapa detik pertama.
func waitHealthy(ctx context.Context, workDir, name string) error {
	deadline := time.Now().Add(healthWindow)

	for {
		status, err := output(ctx, workDir, nil, "docker", "inspect", "-f", "{{.State.Status}} {{.State.Restarting}}", name)
		if err != nil {
			return err
		}

		if strings.TrimSpace(status) != "running false" {
			return fmt.Errorf("status container: %s", strings.TrimSpace(status))
		}

		if time.Now().After(deadline) {
			return nil
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
}

// pruneImages menyimpan 2 image terbaru project (versi sekarang dan sebelumnya).
func pruneImages(ctx context.Context, workDir, projectID string) {
	list, err := output(ctx, workDir, nil, "docker", "image", "ls",
		"--filter", "label=usetovps.project="+projectID,
		"--format", "{{.ID}}",
	)
	if err != nil {
		return
	}

	seen := map[string]bool{}
	var ids []string
	for _, id := range strings.Fields(list) {
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}

	if len(ids) <= 2 {
		return
	}

	for _, id := range ids[2:] {
		_ = execute(ctx, io.Discard, workDir, nil, "docker", "rmi", id)
	}
}

func basicAuthValue(token string) string {
	return base64.StdEncoding.EncodeToString([]byte("x-access-token:" + token))
}

func logf(w io.Writer, format string, args ...any) {
	fmt.Fprintf(w, format+"\n", args...)
}

// execute menjalankan perintah dan mengalirkan stdout+stderr ke w.
func execute(ctx context.Context, w io.Writer, dir string, extraEnv []string, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = append(baseEnv(), extraEnv...)
	cmd.Stdout = w
	cmd.Stderr = w

	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("%s %s: %w", name, args[0], err)
	}

	return nil
}

// output menjalankan perintah dan mengembalikan stdout.
func output(ctx context.Context, dir string, extraEnv []string, name string, args ...string) (string, error) {
	var stdout, stderr bytes.Buffer

	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = append(baseEnv(), extraEnv...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return stdout.String(), fmt.Errorf("%s: %w: %s", name, err, strings.TrimSpace(stderr.String()))
	}

	return stdout.String(), nil
}

// baseEnv hanya meneruskan variabel yang dibutuhkan, sehingga rahasia aplikasi
// (ADMIN_TOKEN, dsb.) tidak ikut terbaca oleh proses anak.
func baseEnv() []string {
	env := []string{"LANG=C.UTF-8"}

	for _, key := range []string{"PATH", "HOME", "DOCKER_HOST", "DOCKER_CONFIG", "XDG_RUNTIME_DIR", "TMPDIR"} {
		if value, ok := os.LookupEnv(key); ok {
			env = append(env, key+"="+value)
		}
	}

	return env
}
