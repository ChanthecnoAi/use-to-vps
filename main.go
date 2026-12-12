package main

import (
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"use-to-vps/internal/api"
	"use-to-vps/internal/auth"
	"use-to-vps/internal/deploy"
	githubapp "use-to-vps/internal/github"
	"use-to-vps/internal/store"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/mem"
)

const (
	defaultAddress = "127.0.0.1:8080"
	defaultDataDir = "data"
	githubStateTTL = 10 * time.Minute
	githubStateKey = "uvps_gh_state"
)

//go:embed public/dist
var publicFiles embed.FS

type Resource struct {
	Usage  float64 `json:"usage"`
	Used   string  `json:"used,omitempty"`
	Total  string  `json:"total,omitempty"`
	Cores  int     `json:"cores,omitempty"`
	Name   string  `json:"name,omitempty"`
	Status string  `json:"status"`
}

type Metrics struct {
	RAM     Resource `json:"ram"`
	CPU     Resource `json:"cpu"`
	GPU     Resource `json:"gpu"`
	Storage Resource `json:"storage"`
}

type Sample struct {
	Time    string  `json:"time"`
	RAM     float64 `json:"ram"`
	CPU     float64 `json:"cpu"`
	GPU     float64 `json:"gpu"`
	Storage float64 `json:"storage"`
}

var (
	mu       sync.RWMutex
	current  Metrics
	history  []Sample
	maxItems = 86400

	githubConfig *githubapp.Config
	appStore     *store.Store
	secureCookie bool
)

func main() {
	var err error

	githubConfig, err = githubapp.LoadConfig()
	if err != nil {
		log.Fatalf("Konfigurasi GitHub gagal: %v", err)
	}

	address := envOr("LISTEN_ADDR", defaultAddress)
	dataDir := envOr("DATA_DIR", defaultDataDir)
	secureCookie = strings.HasPrefix(githubConfig.BaseURL, "https://")

	authenticator, err := auth.New(
		os.Getenv("ADMIN_TOKEN"),
		secureCookie,
		"/api/github/webhook",
		"/api/github/callback",
	)
	if err != nil {
		log.Fatalf("Konfigurasi login gagal: %v", err)
	}

	appStore, err = store.Open(dataDir)
	if err != nil {
		log.Fatalf("Gagal membuka penyimpanan data: %v", err)
	}

	var deployManager *deploy.Manager
	if os.Getenv("DEPLOY_ENABLED") == "true" {
		if err := deploy.Tools(); err != nil {
			log.Fatalf("Deploy diaktifkan tetapi alat belum siap: %v", err)
		}

		deployManager, err = deploy.NewManager(deploy.Options{
			DataDir: dataDir,
			Memory:  envOr("DEPLOY_MEMORY", "512m"),
			CPUs:    envOr("DEPLOY_CPUS", "1"),
		}, appStore, repositoryToken)
		if err != nil {
			log.Fatalf("Konfigurasi deploy gagal: %v", err)
		}
	} else {
		log.Printf("Fitur deploy nonaktif. Set DEPLOY_ENABLED=true untuk mengaktifkannya.")
	}

	go startMonitoring()

	mux := http.NewServeMux()

	mux.HandleFunc("/api/login", authenticator.Login)
	mux.HandleFunc("/api/logout", authenticator.Logout)
	mux.HandleFunc("/api/session", sessionHandler)

	mux.HandleFunc("/api/metrics", metricsHandler)
	mux.HandleFunc("/api/history", historyHandler)

	mux.HandleFunc("/api/github/connect", githubConnectHandler)
	mux.HandleFunc("/api/github/callback", githubCallbackHandler)
	mux.HandleFunc("/api/github/repositories", githubRepositoriesHandler)

	(&api.API{Store: appStore, GitHub: githubConfig, Deploys: deployManager}).Register(mux)

	staticFiles, err := fs.Sub(publicFiles, "public/dist")
	if err != nil {
		log.Fatal(err)
	}

	fileServer := http.FileServer(http.FS(staticFiles))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}

		name := strings.TrimPrefix(r.URL.Path, "/")
		if name == "" {
			name = "index.html"
		}

		if _, err := fs.Stat(staticFiles, name); err != nil {
			if strings.Contains(name, ".") {
				http.NotFound(w, r)
				return
			}
			r.URL.Path = "/"
		}

		fileServer.ServeHTTP(w, r)
	})

	listener, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatalf("Gagal menjalankan server: %v", err)
	}

	warnIfExposed(address)

	serverURL := "http://" + address
	log.Printf("Use To VPS berjalan di %s", serverURL)

	if os.Getenv("OPEN_BROWSER") != "false" {
		go func() {
			time.Sleep(300 * time.Millisecond)
			if err := openBrowser(serverURL); err != nil {
				log.Printf("Buka browser secara manual: %s", serverURL)
			}
		}()
	}

	server := &http.Server{
		Handler:           securityHeaders(authenticator.Middleware(mux)),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func envOr(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}

	return fallback
}

func warnIfExposed(address string) {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return
	}

	if ip := net.ParseIP(host); host == "localhost" || (ip != nil && ip.IsLoopback()) {
		return
	}

	log.Printf("PERINGATAN: server mendengarkan di %s (bukan loopback). Pasang HTTPS lewat reverse proxy dan jangan buka port ini langsung ke internet.", address)
}

// repositoryToken membuat token baca-saja untuk satu repository ("owner/nama").
func repositoryToken(repository string) (string, error) {
	installationID := appStore.InstallationID()
	if installationID == 0 {
		return "", fmt.Errorf("GitHub belum terhubung")
	}

	_, name, ok := strings.Cut(repository, "/")
	if !ok || name == "" {
		return "", fmt.Errorf("nama repository tidak valid")
	}

	token, err := githubapp.CreateRepoReadToken(githubConfig, installationID, name)
	if err != nil {
		return "", err
	}

	return token.Token, nil
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("Content-Security-Policy",
			"default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; "+
				"script-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'")

		if strings.HasPrefix(r.URL.Path, "/api/") {
			h.Set("Cache-Control", "no-store")
		}

		next.ServeHTTP(w, r)
	})
}

func sessionHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Sampai di sini berarti middleware sudah memverifikasi sesi.
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"authenticated": true})
}

func startMonitoring() {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	collectMetrics()

	for range ticker.C {
		collectMetrics()
	}
}

func collectMetrics() {
	var result Metrics

	ram, err := mem.VirtualMemory()
	if err == nil {
		result.RAM = Resource{
			Usage:  ram.UsedPercent,
			Used:   fmt.Sprintf("%.1f GB", float64(ram.Used)/1e9),
			Total:  fmt.Sprintf("%.1f GB", float64(ram.Total)/1e9),
			Status: "Active",
		}
	}

	cpuUsage, err := cpu.Percent(0, false)
	if err == nil && len(cpuUsage) > 0 {
		status := "Idle"
		if cpuUsage[0] > 0 {
			status = "Active"
		}

		result.CPU = Resource{
			Usage:  cpuUsage[0],
			Cores:  runtime.NumCPU(),
			Status: status,
		}
	}

	result.GPU = readGPU()

	storage, err := disk.Usage("/")
	if err == nil {
		result.Storage = Resource{
			Usage:  storage.UsedPercent,
			Used:   fmt.Sprintf("%.1f GB", float64(storage.Used)/1e9),
			Total:  fmt.Sprintf("%.1f GB", float64(storage.Total)/1e9),
			Status: "Available",
		}
	}

	sample := Sample{
		Time:    time.Now().Format(time.RFC3339),
		RAM:     result.RAM.Usage,
		CPU:     result.CPU.Usage,
		GPU:     result.GPU.Usage,
		Storage: result.Storage.Usage,
	}

	mu.Lock()
	current = result
	history = append(history, sample)

	if len(history) > maxItems {
		history = history[len(history)-maxItems:]
	}
	mu.Unlock()
}

func readGPU() Resource {
	result := Resource{
		Usage:  0,
		Name:   "Not detected",
		Status: "Not Available",
	}

	output, err := exec.Command(
		"nvidia-smi",
		"--query-gpu=name,utilization.gpu",
		"--format=csv,noheader,nounits",
	).Output()

	if err != nil {
		return result
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) == "" {
		return result
	}

	parts := strings.SplitN(lines[0], ",", 2)
	if len(parts) != 2 {
		return result
	}

	usage, err := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	if err != nil {
		return result
	}

	return Resource{
		Usage:  usage,
		Name:   strings.TrimSpace(parts[0]),
		Status: "Active",
	}
}

func metricsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	mu.RLock()
	data := current
	mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func historyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	mu.RLock()
	data := make([]Sample, len(history))
	copy(data, history)
	mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func githubConnectHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		http.Error(w, "Gagal membuat state", http.StatusInternalServerError)
		return
	}
	state := hex.EncodeToString(buf)

	http.SetCookie(w, &http.Cookie{
		Name:     githubStateKey,
		Value:    state,
		Path:     "/api/github",
		MaxAge:   int(githubStateTTL.Seconds()),
		HttpOnly: true,
		Secure:   secureCookie,
		SameSite: http.SameSiteLaxMode,
	})

	installURL := "https://github.com/apps/" +
		url.PathEscape(githubConfig.AppSlug) +
		"/installations/new?state=" + url.QueryEscape(state)

	http.Redirect(w, r, installURL, http.StatusFound)
}

func githubCallbackHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	cookie, err := r.Cookie(githubStateKey)
	given := r.URL.Query().Get("state")
	if err != nil || cookie.Value == "" ||
		subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(given)) != 1 {
		http.Error(w, "State tidak valid atau kedaluwarsa. Mulai ulang dari tombol Connect GitHub.", http.StatusBadRequest)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     githubStateKey,
		Path:     "/api/github",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   secureCookie,
		SameSite: http.SameSiteLaxMode,
	})

	installationID, err := strconv.ParseInt(
		r.URL.Query().Get("installation_id"),
		10,
		64,
	)
	if err != nil || installationID <= 0 {
		http.Error(w, "Installation ID tidak valid", http.StatusBadRequest)
		return
	}

	if err := githubapp.ValidateInstallation(githubConfig, installationID); err != nil {
		log.Printf("Validasi GitHub gagal: %v", err)
		http.Error(w, "Instalasi GitHub tidak valid", http.StatusForbidden)
		return
	}

	if err := appStore.SetInstallationID(installationID); err != nil {
		log.Printf("Gagal menyimpan installation ID: %v", err)
		http.Error(w, "Gagal menyimpan koneksi GitHub", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/project?github=connected", http.StatusFound)
}

func githubRepositoriesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	installationID := appStore.InstallationID()
	if installationID == 0 {
		http.Error(w, "GitHub belum terhubung", http.StatusConflict)
		return
	}

	repositories, err := githubapp.ListRepositories(
		githubConfig,
		installationID,
	)
	if err != nil {
		log.Printf("Gagal mengambil repository: %v", err)
		http.Error(w, "Gagal mengambil repository GitHub", http.StatusBadGateway)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"repositories": repositories,
	})
}

func openBrowser(targetURL string) error {
	var command *exec.Cmd

	switch runtime.GOOS {
	case "windows":
		command = exec.Command(
			"rundll32",
			"url.dll,FileProtocolHandler",
			targetURL,
		)
	case "darwin":
		command = exec.Command("open", targetURL)
	default:
		command = exec.Command("xdg-open", targetURL)
	}

	if err := command.Start(); err != nil {
		return err
	}

	return command.Process.Release()
}
