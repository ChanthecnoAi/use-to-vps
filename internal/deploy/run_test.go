package deploy

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const fakeGit = `#!/bin/sh
echo "git $*" >> "$FAKE_LOG"
echo "GITENV count=$GIT_CONFIG_COUNT key=$GIT_CONFIG_KEY_0 adminleak=$ADMIN_TOKEN" >> "$FAKE_LOG"
case "$1" in
  clone)
    for last; do :; done
    mkdir -p "$last/.git"
    echo "FROM scratch" > "$last/Dockerfile"
    ;;
  -C)
    echo "0123456789abcdef0123456789abcdef01234567"
    ;;
esac
`

const fakeDocker = `#!/bin/sh
echo "docker $*" >> "$FAKE_LOG"
case "$1" in
  inspect)
    case "$3" in
      *Config.Image*) [ -f "$FAKE_DIR/previous" ] && cat "$FAKE_DIR/previous"; exit 0 ;;
      *) echo "running false"; exit 0 ;;
    esac
    ;;
  run)
    if [ -f "$FAKE_DIR/fail_run" ]; then
      case "$*" in *":newdeploy"*|*":12345678"*) echo "port sudah dipakai" >&2; exit 1 ;; esac
    fi
    ;;
  image) echo "id1"; echo "id2"; echo "id3" ;;
esac
exit 0
`

func setup(t *testing.T) (dir string, logPath string) {
	t.Helper()

	dir = t.TempDir()
	bin := filepath.Join(dir, "bin")
	os.MkdirAll(bin, 0o755)

	logPath = filepath.Join(dir, "calls.log")
	fill := strings.NewReplacer("$FAKE_LOG", logPath, "$FAKE_DIR", dir)

	// Path ditulis langsung ke skrip karena proses anak sengaja tidak
	// mewarisi environment aplikasi.
	os.WriteFile(filepath.Join(bin, "git"), []byte(fill.Replace(fakeGit)), 0o755)
	os.WriteFile(filepath.Join(bin, "docker"), []byte(fill.Replace(fakeDocker)), 0o755)

	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	t.Setenv("ADMIN_TOKEN", "rahasia-admin-yang-tidak-boleh-bocor")

	old := healthWindow
	healthWindow = 10 * time.Millisecond
	t.Cleanup(func() { healthWindow = old })

	return dir, logPath
}

func request() Request {
	return Request{
		ProjectID: "abcdef12", DeployID: "12345678", Repository: "owner/repo",
		Branch: "main", Token: "ghs_TOKEN", ContainerPort: 3000, HostPort: 20000,
	}
}

func TestRunSuccess(t *testing.T) {
	dir, logPath := setup(t)
	opts := Options{DataDir: filepath.Join(dir, "data"), Memory: "512m", CPUs: "1"}

	var out bytes.Buffer
	result, err := Run(context.Background(), opts, request(), &out)
	if err != nil {
		t.Fatalf("Run gagal: %v\n%s", err, out.String())
	}
	if result.Commit != "0123456789abcdef0123456789abcdef01234567" {
		t.Fatalf("commit = %q", result.Commit)
	}

	raw, _ := os.ReadFile(logPath)
	calls := string(raw)

	for _, want := range []string{
		"git clone --depth 1 --branch main -- https://github.com/owner/repo.git",
		"docker build --label usetovps.project=abcdef12 -t usetovps/abcdef12:12345678",
		"docker rm -f usetovps-abcdef12",
		"-p 127.0.0.1:20000:3000",
		"--memory 512m",
		"--security-opt no-new-privileges",
	} {
		if !strings.Contains(calls, want) {
			t.Errorf("perintah tidak ditemukan: %q\n%s", want, calls)
		}
	}

	if strings.Contains(calls, "ghs_TOKEN") {
		t.Error("token bocor ke argumen perintah")
	}
	if strings.Contains(calls, "rahasia-admin") {
		t.Error("ADMIN_TOKEN bocor ke proses anak")
	}
	if !strings.Contains(calls, "count=1 key=http.extraheader") {
		t.Error("token seharusnya dikirim lewat GIT_CONFIG_*")
	}
	if strings.Contains(out.String(), "ghs_TOKEN") {
		t.Error("token bocor ke log")
	}
	if _, err := os.Stat(filepath.Join(opts.DataDir, "builds", "abcdef12", "12345678")); !os.IsNotExist(err) {
		t.Error("folder build sementara seharusnya dihapus")
	}
}

func TestRunRollbackWhenContainerFails(t *testing.T) {
	dir, logPath := setup(t)
	opts := Options{DataDir: filepath.Join(dir, "data"), Memory: "512m", CPUs: "1"}

	os.WriteFile(filepath.Join(dir, "previous"), []byte("usetovps/abcdef12:oldoldol\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "fail_run"), nil, 0o644)

	var out bytes.Buffer
	_, err := Run(context.Background(), opts, request(), &out)
	if err == nil {
		t.Fatal("seharusnya gagal")
	}

	raw, _ := os.ReadFile(logPath)
	if !strings.Contains(string(raw), "usetovps/abcdef12:oldoldol") {
		t.Errorf("rollback ke image lama tidak dijalankan:\n%s", raw)
	}
	if !strings.Contains(out.String(), "Rollback berhasil") {
		t.Errorf("log tidak menyebut rollback:\n%s", out.String())
	}
}

func TestRunRejectsInvalidRequestBeforeAnyCommand(t *testing.T) {
	dir, logPath := setup(t)
	opts := Options{DataDir: filepath.Join(dir, "data"), Memory: "512m", CPUs: "1"}

	r := request()
	r.Branch = "--upload-pack=evil"

	if _, err := Run(context.Background(), opts, r, &bytes.Buffer{}); err == nil {
		t.Fatal("seharusnya ditolak")
	}
	if _, err := os.Stat(logPath); !os.IsNotExist(err) {
		t.Fatal("tidak boleh ada perintah yang dijalankan")
	}
}
