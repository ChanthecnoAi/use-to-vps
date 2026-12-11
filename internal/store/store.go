// Package store menyimpan data aplikasi (installation GitHub dan daftar
// project) ke satu file JSON agar tidak hilang saat server restart.
package store

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"time"
)

const (
	StatusQueued   = "queued"
	StatusBuilding = "building"
	StatusRunning  = "running"
	StatusFailed   = "failed"

	minHostPort = 20000
	maxHostPort = 29999
)

var (
	ErrNotFound      = errors.New("project tidak ditemukan")
	ErrNameTaken     = errors.New("nama project sudah digunakan")
	ErrInvalidName   = errors.New("nama project hanya boleh huruf, angka, '-' dan '_' (maksimal 40 karakter)")
	ErrDescTooLong   = errors.New("deskripsi maksimal 200 karakter")
	ErrNoFreePort    = errors.New("tidak ada port host yang tersedia")
	projectNameRegex = regexp.MustCompile(`^[A-Za-z0-9_-]{1,40}$`)
)

type Deployment struct {
	ID         string     `json:"id"`
	Status     string     `json:"status"`
	Commit     string     `json:"commit,omitempty"`
	Error      string     `json:"error,omitempty"`
	StartedAt  time.Time  `json:"started_at"`
	FinishedAt *time.Time `json:"finished_at,omitempty"`
}

type Project struct {
	ID            string      `json:"id"`
	Name          string      `json:"name"`
	Description   string      `json:"description"`
	Repository    string      `json:"repository,omitempty"`
	RepositoryURL string      `json:"repository_url,omitempty"`
	Branch        string      `json:"branch,omitempty"`
	Language      string      `json:"language,omitempty"`
	Port          int         `json:"port"`
	HostPort      int         `json:"host_port"`
	CreatedAt     time.Time   `json:"created_at"`
	Deployment    *Deployment `json:"deployment,omitempty"`
}

type data struct {
	InstallationID int64     `json:"installation_id"`
	Projects       []Project `json:"projects"`
}

type Store struct {
	mu   sync.RWMutex
	path string
	data data
}

// Open membuka (atau membuat) store di dalam dir. Deployment yang masih
// berstatus queued/building dari proses sebelumnya ditandai gagal.
func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("gagal membuat folder data: %w", err)
	}

	s := &Store{path: filepath.Join(dir, "state.json")}

	raw, err := os.ReadFile(s.path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return s, nil
	case err != nil:
		return nil, fmt.Errorf("gagal membaca %s: %w", s.path, err)
	}

	if err := json.Unmarshal(raw, &s.data); err != nil {
		return nil, fmt.Errorf("%s rusak: %w", s.path, err)
	}

	interrupted := false
	now := time.Now().UTC()
	for i := range s.data.Projects {
		d := s.data.Projects[i].Deployment
		if d != nil && (d.Status == StatusQueued || d.Status == StatusBuilding) {
			d.Status = StatusFailed
			d.Error = "deploy terhenti karena server dihentikan"
			d.FinishedAt = &now
			interrupted = true
		}
	}

	if interrupted {
		if err := s.saveLocked(); err != nil {
			return nil, err
		}
	}

	return s, nil
}

func (s *Store) InstallationID() int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.data.InstallationID
}

func (s *Store) SetInstallationID(id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	previous := s.data.InstallationID
	s.data.InstallationID = id

	if err := s.saveLocked(); err != nil {
		s.data.InstallationID = previous
		return err
	}

	return nil
}

func (s *Store) List() []Project {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]Project, len(s.data.Projects))
	for i, p := range s.data.Projects {
		result[i] = clone(p)
	}

	return result
}

func (s *Store) Get(id string) (Project, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, p := range s.data.Projects {
		if p.ID == id {
			return clone(p), nil
		}
	}

	return Project{}, ErrNotFound
}

func (s *Store) Create(name, description string) (Project, error) {
	if !projectNameRegex.MatchString(name) {
		return Project{}, ErrInvalidName
	}
	if len([]rune(description)) > 200 {
		return Project{}, ErrDescTooLong
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	used := map[int]bool{}
	for _, p := range s.data.Projects {
		if p.Name == name {
			return Project{}, ErrNameTaken
		}
		used[p.HostPort] = true
	}

	hostPort := 0
	for port := minHostPort; port <= maxHostPort; port++ {
		if !used[port] {
			hostPort = port
			break
		}
	}
	if hostPort == 0 {
		return Project{}, ErrNoFreePort
	}

	id, err := RandomID()
	if err != nil {
		return Project{}, err
	}

	project := Project{
		ID:          id,
		Name:        name,
		Description: description,
		Port:        3000,
		HostPort:    hostPort,
		CreatedAt:   time.Now().UTC(),
	}

	s.data.Projects = append([]Project{project}, s.data.Projects...)

	if err := s.saveLocked(); err != nil {
		s.data.Projects = s.data.Projects[1:]
		return Project{}, err
	}

	return clone(project), nil
}

// Update menjalankan fn pada salinan project lalu menyimpan hasilnya.
// Jika fn mengembalikan error, tidak ada yang berubah.
func (s *Store) Update(id string, fn func(*Project) error) (Project, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.data.Projects {
		if s.data.Projects[i].ID != id {
			continue
		}

		updated := clone(s.data.Projects[i])
		if err := fn(&updated); err != nil {
			return Project{}, err
		}

		previous := s.data.Projects[i]
		s.data.Projects[i] = updated

		if err := s.saveLocked(); err != nil {
			s.data.Projects[i] = previous
			return Project{}, err
		}

		return clone(updated), nil
	}

	return Project{}, ErrNotFound
}

func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.data.Projects {
		if s.data.Projects[i].ID != id {
			continue
		}

		previous := s.data.Projects
		next := make([]Project, 0, len(previous)-1)
		next = append(next, previous[:i]...)
		next = append(next, previous[i+1:]...)
		s.data.Projects = next

		if err := s.saveLocked(); err != nil {
			s.data.Projects = previous
			return err
		}

		return nil
	}

	return ErrNotFound
}

// RandomID membuat ID acak 8 karakter hex.
func RandomID() (string, error) {
	buf := make([]byte, 4)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("gagal membuat ID acak: %w", err)
	}

	return hex.EncodeToString(buf), nil
}

func clone(p Project) Project {
	if p.Deployment != nil {
		d := *p.Deployment
		if d.FinishedAt != nil {
			finished := *d.FinishedAt
			d.FinishedAt = &finished
		}
		p.Deployment = &d
	}

	return p
}

// saveLocked menulis state secara atomik (file sementara lalu rename).
// Pemanggil wajib memegang s.mu.
func (s *Store) saveLocked() error {
	encoded, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return fmt.Errorf("gagal menyusun state: %w", err)
	}

	tmp, err := os.CreateTemp(filepath.Dir(s.path), "state-*.tmp")
	if err != nil {
		return fmt.Errorf("gagal membuat file sementara: %w", err)
	}
	tmpName := tmp.Name()

	cleanup := func() {
		tmp.Close()
		os.Remove(tmpName)
	}

	if err := tmp.Chmod(0o600); err != nil {
		cleanup()
		return err
	}
	if _, err := tmp.Write(encoded); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Sync(); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, s.path); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("gagal menyimpan state: %w", err)
	}

	return nil
}
