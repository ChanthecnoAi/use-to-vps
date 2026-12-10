package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	githubapp "use-to-vps/internal/github"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/mem"
)

const address = "127.0.0.1:8080"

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

	githubConfig         *githubapp.Config
	githubMu             sync.RWMutex
	githubInstallationID int64
)

func main() {
	var err error

	githubConfig, err = githubapp.LoadConfig()
	if err != nil {
		log.Fatalf("Konfigurasi GitHub gagal: %v", err)
	}

	go startMonitoring()

	mux := http.NewServeMux()

	mux.HandleFunc("/api/metrics", metricsHandler)
	mux.HandleFunc("/api/history", historyHandler)

	mux.HandleFunc("/api/github/connect", githubConnectHandler)
	mux.HandleFunc("/api/github/callback", githubCallbackHandler)
	mux.HandleFunc("/api/github/repositories", githubRepositoriesHandler)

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

	serverURL := "http://" + address
	log.Printf("Use To VPS berjalan di %s", serverURL)

	go func() {
		time.Sleep(300 * time.Millisecond)
		if err := openBrowser(serverURL); err != nil {
			log.Printf("Buka browser secara manual: %s", serverURL)
		}
	}()

	server := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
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

	installURL := "https://github.com/apps/" +
		url.PathEscape(githubConfig.AppSlug) +
		"/installations/new"

	http.Redirect(w, r, installURL, http.StatusFound)
}

func githubCallbackHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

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

	githubMu.Lock()
	githubInstallationID = installationID
	githubMu.Unlock()

	http.Redirect(w, r, "/project?github=connected", http.StatusFound)
}

func githubRepositoriesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	githubMu.RLock()
	installationID := githubInstallationID
	githubMu.RUnlock()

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
