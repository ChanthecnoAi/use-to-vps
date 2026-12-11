package deploy

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"use-to-vps/internal/store"
)

const (
	deployTimeout = 15 * time.Minute
	maxLogBytes   = 2 << 20 // 2 MB per deploy
	logTailBytes  = 64 << 10
)

var (
	ErrBusy      = errors.New("deploy untuk project ini sedang berjalan")
	ErrNotLinked = errors.New("project belum terhubung ke repository")
)

// Manager mengatur deploy per project: satu deploy aktif per project,
// status disimpan di store, log disimpan di DataDir/logs.
type Manager struct {
	opts  Options
	store *store.Store
	// Token mengembalikan token baca-saja untuk repository ("owner/nama").
	token func(repository string) (string, error)

	mu      sync.Mutex
	running map[string]bool
	pending map[string]bool // push masuk saat deploy berjalan: ulangi sesudahnya
	wg      sync.WaitGroup
}

func NewManager(opts Options, s *store.Store, token func(repository string) (string, error)) (*Manager, error) {
	if err := opts.Validate(); err != nil {
		return nil, err
	}

	if err := os.MkdirAll(filepath.Join(opts.DataDir, "logs"), 0o700); err != nil {
		return nil, fmt.Errorf("gagal membuat folder log: %w", err)
	}

	return &Manager{
		opts:    opts,
		store:   s,
		token:   token,
		running: map[string]bool{},
		pending: map[string]bool{},
	}, nil
}

// Start memulai deploy di latar belakang dan langsung mengembalikan hasil validasi awal.
// Jika deploy project sedang berjalan: queueIfBusy=false mengembalikan ErrBusy,
// queueIfBusy=true menjadwalkan satu deploy ulang setelah yang berjalan selesai.
func (m *Manager) Start(projectID string, queueIfBusy bool) (store.Deployment, error) {
	if err := Tools(); err != nil {
		return store.Deployment{}, err
	}

	project, err := m.store.Get(projectID)
	if err != nil {
		return store.Deployment{}, err
	}
	if project.Repository == "" || project.Branch == "" {
		return store.Deployment{}, ErrNotLinked
	}

	m.mu.Lock()
	if m.running[projectID] {
		if queueIfBusy {
			m.pending[projectID] = true
			m.mu.Unlock()
			return store.Deployment{}, nil
		}
		m.mu.Unlock()
		return store.Deployment{}, ErrBusy
	}
	m.running[projectID] = true
	m.mu.Unlock()

	deployID, err := store.RandomID()
	if err != nil {
		m.release(projectID)
		return store.Deployment{}, err
	}

	deployment := store.Deployment{
		ID:        deployID,
		Status:    store.StatusQueued,
		StartedAt: time.Now().UTC(),
	}

	if _, err := m.store.Update(projectID, func(p *store.Project) error {
		d := deployment
		p.Deployment = &d
		return nil
	}); err != nil {
		m.release(projectID)
		return store.Deployment{}, err
	}

	m.wg.Add(1)
	go m.execute(project, deployID)

	return deployment, nil
}

// IsRunning melaporkan apakah project sedang di-deploy.
func (m *Manager) IsRunning(projectID string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	return m.running[projectID]
}

// Wait menunggu semua deploy selesai (dipakai saat shutdown dan test).
func (m *Manager) Wait() {
	m.wg.Wait()
}

// LogTail mengembalikan bagian akhir log deploy terakhir project.
func (m *Manager) LogTail(projectID string) (string, error) {
	if !projectIDRegex.MatchString(projectID) {
		return "", store.ErrNotFound
	}

	file, err := os.Open(m.logPath(projectID))
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return "", err
	}

	offset := info.Size() - logTailBytes
	if offset < 0 {
		offset = 0
	}
	if _, err := file.Seek(offset, io.SeekStart); err != nil {
		return "", err
	}

	data, err := io.ReadAll(file)
	if err != nil {
		return "", err
	}

	return string(data), nil
}

func (m *Manager) execute(project store.Project, deployID string) {
	defer m.wg.Done()
	defer m.releaseAndRequeue(project.ID)

	logFile, err := os.OpenFile(m.logPath(project.ID), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		m.finish(project.ID, deployID, "", fmt.Errorf("gagal membuka file log: %w", err))
		return
	}
	defer logFile.Close()

	logWriter := &cappedWriter{w: logFile, remaining: maxLogBytes}

	m.setStatus(project.ID, deployID, store.StatusBuilding)

	ctx, cancel := context.WithTimeout(context.Background(), deployTimeout)
	defer cancel()

	fmt.Fprintf(logWriter, "Deploy %s dimulai %s\n", deployID, time.Now().UTC().Format(time.RFC3339))

	token, err := m.token(project.Repository)
	if err != nil {
		log.Printf("deploy %s: gagal membuat token GitHub: %v", project.ID, err)
		fmt.Fprintf(logWriter, "Gagal membuat token GitHub (lihat log server).\n")
		m.finish(project.ID, deployID, "", errors.New("gagal membuat token GitHub"))
		return
	}

	result, err := Run(ctx, m.opts, Request{
		ProjectID:     project.ID,
		DeployID:      deployID,
		Repository:    project.Repository,
		Branch:        project.Branch,
		Token:         token,
		ContainerPort: project.Port,
		HostPort:      project.HostPort,
	}, logWriter)

	if err != nil {
		fmt.Fprintf(logWriter, "\nGAGAL: %v\n", err)
	}

	m.finish(project.ID, deployID, result.Commit, err)
}

func (m *Manager) setStatus(projectID, deployID, status string) {
	_, err := m.store.Update(projectID, func(p *store.Project) error {
		if p.Deployment != nil && p.Deployment.ID == deployID {
			p.Deployment.Status = status
		}
		return nil
	})
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		log.Printf("deploy %s: gagal menyimpan status: %v", projectID, err)
	}
}

func (m *Manager) finish(projectID, deployID, commit string, runErr error) {
	now := time.Now().UTC()

	_, err := m.store.Update(projectID, func(p *store.Project) error {
		if p.Deployment == nil || p.Deployment.ID != deployID {
			return nil
		}

		p.Deployment.FinishedAt = &now
		p.Deployment.Commit = commit

		if runErr != nil {
			p.Deployment.Status = store.StatusFailed
			p.Deployment.Error = shorten(runErr.Error(), 300)
		} else {
			p.Deployment.Status = store.StatusRunning
			p.Deployment.Error = ""
		}

		return nil
	})
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		log.Printf("deploy %s: gagal menyimpan hasil: %v", projectID, err)
	}
}

func (m *Manager) release(projectID string) {
	m.mu.Lock()
	delete(m.running, projectID)
	m.mu.Unlock()
}

func (m *Manager) releaseAndRequeue(projectID string) {
	m.mu.Lock()
	again := m.pending[projectID]
	delete(m.pending, projectID)
	delete(m.running, projectID)
	m.mu.Unlock()

	if !again {
		return
	}

	if _, err := m.Start(projectID, false); err != nil {
		log.Printf("deploy %s: gagal menjadwalkan ulang: %v", projectID, err)
	}
}

func (m *Manager) logPath(projectID string) string {
	return filepath.Join(m.opts.DataDir, "logs", projectID+".log")
}

func shorten(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}

	return string(runes[:limit]) + "…"
}

// cappedWriter membuang tulisan setelah batas ukuran tercapai.
type cappedWriter struct {
	w         io.Writer
	remaining int
}

func (c *cappedWriter) Write(p []byte) (int, error) {
	if c.remaining <= 0 {
		return len(p), nil
	}

	chunk := p
	if len(chunk) > c.remaining {
		chunk = chunk[:c.remaining]
	}

	n, err := c.w.Write(chunk)
	c.remaining -= n

	return len(p), err
}
