// Package api berisi handler HTTP untuk project, deploy, dan webhook GitHub.
package api

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"

	"use-to-vps/internal/deploy"
	githubapp "use-to-vps/internal/github"
	"use-to-vps/internal/store"
)

var projectIDRegex = regexp.MustCompile(`^[a-f0-9]{8}$`)

type API struct {
	Store  *store.Store
	GitHub *githubapp.Config
	// Deploys bernilai nil jika fitur deploy dimatikan (DEPLOY_ENABLED bukan true).
	Deploys *deploy.Manager
}

// Register memasang semua route API project dan webhook.
func (a *API) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/projects", a.listProjects)
	mux.HandleFunc("POST /api/projects", a.createProject)
	mux.HandleFunc("DELETE /api/projects/{id}", a.deleteProject)
	mux.HandleFunc("PUT /api/projects/{id}/repository", a.linkRepository)
	mux.HandleFunc("POST /api/projects/{id}/deploy", a.startDeploy)
	mux.HandleFunc("GET /api/projects/{id}/logs", a.projectLogs)
	mux.HandleFunc("POST /api/github/webhook", a.webhook)
}

func (a *API) listProjects(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"projects":       a.Store.List(),
		"deploy_enabled": a.Deploys != nil,
	})
}

func (a *API) createProject(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}

	project, err := a.Store.Create(strings.TrimSpace(body.Name), strings.TrimSpace(body.Description))
	switch {
	case errors.Is(err, store.ErrInvalidName), errors.Is(err, store.ErrDescTooLong):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, store.ErrNameTaken):
		writeError(w, http.StatusConflict, err.Error())
	case err != nil:
		log.Printf("gagal membuat project: %v", err)
		writeError(w, http.StatusInternalServerError, "gagal menyimpan project")
	default:
		writeJSON(w, http.StatusCreated, project)
	}
}

func (a *API) deleteProject(w http.ResponseWriter, r *http.Request) {
	id, ok := projectID(w, r)
	if !ok {
		return
	}

	if a.Deploys != nil && a.Deploys.IsRunning(id) {
		writeError(w, http.StatusConflict, "tunggu deploy selesai sebelum menghapus project")
		return
	}

	if err := a.Store.Delete(id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		log.Printf("gagal menghapus project %s: %v", id, err)
		writeError(w, http.StatusInternalServerError, "gagal menghapus project")
		return
	}

	// Container dan image ikut dibersihkan agar port host dan disk tidak tertahan.
	if err := deploy.Remove(r.Context(), id); err != nil {
		log.Printf("project %s dihapus, tetapi pembersihan Docker gagal: %v", id, err)
	}

	w.WriteHeader(http.StatusNoContent)
}

func (a *API) linkRepository(w http.ResponseWriter, r *http.Request) {
	id, ok := projectID(w, r)
	if !ok {
		return
	}

	var body struct {
		FullName string `json:"full_name"`
		Port     int    `json:"port"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}

	if body.Port != 0 && (body.Port < 1 || body.Port > 65535) {
		writeError(w, http.StatusBadRequest, "port harus 1-65535")
		return
	}

	installationID := a.Store.InstallationID()
	if installationID == 0 {
		writeError(w, http.StatusConflict, "GitHub belum terhubung")
		return
	}

	// Repository hanya diterima jika memang ada di installation GitHub App ini.
	repositories, err := githubapp.ListRepositories(a.GitHub, installationID)
	if err != nil {
		log.Printf("gagal mengambil repository: %v", err)
		writeError(w, http.StatusBadGateway, "gagal mengambil repository GitHub")
		return
	}

	var selected *githubapp.Repository
	for i := range repositories {
		if repositories[i].FullName == body.FullName {
			selected = &repositories[i]
			break
		}
	}
	if selected == nil {
		writeError(w, http.StatusBadRequest, "repository tidak ditemukan pada instalasi GitHub")
		return
	}

	project, err := a.Store.Update(id, func(p *store.Project) error {
		p.Repository = selected.FullName
		p.RepositoryURL = selected.HTMLURL
		p.Branch = selected.DefaultBranch
		p.Language = selected.Language
		if body.Port != 0 {
			p.Port = body.Port
		}
		return nil
	})
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		log.Printf("gagal menyimpan repository project %s: %v", id, err)
		writeError(w, http.StatusInternalServerError, "gagal menyimpan project")
		return
	}

	writeJSON(w, http.StatusOK, project)
}

func (a *API) startDeploy(w http.ResponseWriter, r *http.Request) {
	id, ok := projectID(w, r)
	if !ok {
		return
	}

	if a.Deploys == nil {
		writeError(w, http.StatusServiceUnavailable, "fitur deploy dimatikan; set DEPLOY_ENABLED=true lalu jalankan ulang server")
		return
	}

	deployment, err := a.Deploys.Start(id, false)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, deploy.ErrBusy):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, deploy.ErrNotLinked):
		writeError(w, http.StatusBadRequest, err.Error())
	case err != nil:
		log.Printf("gagal memulai deploy %s: %v", id, err)
		writeError(w, http.StatusInternalServerError, err.Error())
	default:
		writeJSON(w, http.StatusAccepted, deployment)
	}
}

func (a *API) projectLogs(w http.ResponseWriter, r *http.Request) {
	id, ok := projectID(w, r)
	if !ok {
		return
	}

	if _, err := a.Store.Get(id); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	if a.Deploys == nil {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		return
	}

	logs, err := a.Deploys.LogTail(id)
	if err != nil {
		log.Printf("gagal membaca log %s: %v", id, err)
		writeError(w, http.StatusInternalServerError, "gagal membaca log")
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = io.WriteString(w, logs)
}

// webhook menerima event push GitHub dan men-deploy project yang cocok.
// Dilindungi tanda tangan HMAC (GITHUB_WEBHOOK_SECRET), bukan sesi login.
func (a *API) webhook(w http.ResponseWriter, r *http.Request) {
	secret := a.GitHub.WebhookSecret
	if secret == "" {
		http.NotFound(w, r)
		return
	}

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 5<<20))
	if err != nil {
		writeError(w, http.StatusRequestEntityTooLarge, "payload terlalu besar")
		return
	}

	if !validSignature(secret, body, r.Header.Get("X-Hub-Signature-256")) {
		writeError(w, http.StatusUnauthorized, "tanda tangan tidak valid")
		return
	}

	switch r.Header.Get("X-GitHub-Event") {
	case "ping":
		writeJSON(w, http.StatusOK, map[string]string{"status": "pong"})
	case "push":
		a.handlePush(w, body)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func (a *API) handlePush(w http.ResponseWriter, body []byte) {
	var event struct {
		Ref        string `json:"ref"`
		Deleted    bool   `json:"deleted"`
		Repository struct {
			FullName string `json:"full_name"`
		} `json:"repository"`
		Installation struct {
			ID int64 `json:"id"`
		} `json:"installation"`
	}

	if err := json.Unmarshal(body, &event); err != nil {
		writeError(w, http.StatusBadRequest, "payload tidak valid")
		return
	}

	if a.Deploys == nil || event.Deleted {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if stored := a.Store.InstallationID(); stored == 0 || event.Installation.ID != stored {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	started := 0
	for _, project := range a.Store.List() {
		if !strings.EqualFold(project.Repository, event.Repository.FullName) ||
			project.Branch == "" ||
			event.Ref != "refs/heads/"+project.Branch {
			continue
		}

		if _, err := a.Deploys.Start(project.ID, true); err != nil {
			log.Printf("webhook: deploy %s gagal dimulai: %v", project.Name, err)
			continue
		}
		started++
	}

	writeJSON(w, http.StatusAccepted, map[string]int{"deployments": started})
}

func validSignature(secret string, body []byte, header string) bool {
	hexSignature, ok := strings.CutPrefix(header, "sha256=")
	if !ok {
		return false
	}

	provided, err := hex.DecodeString(hexSignature)
	if err != nil {
		return false
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)

	return hmac.Equal(provided, mac.Sum(nil))
}

func projectID(w http.ResponseWriter, r *http.Request) (string, bool) {
	id := r.PathValue("id")
	if !projectIDRegex.MatchString(id) {
		writeError(w, http.StatusNotFound, "project tidak ditemukan")
		return "", false
	}

	return id, true
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<16)

	if err := json.NewDecoder(r.Body).Decode(target); err != nil {
		writeError(w, http.StatusBadRequest, "permintaan tidak valid")
		return false
	}

	return true
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
