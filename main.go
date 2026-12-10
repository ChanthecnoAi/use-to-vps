
package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/mem"
)

const address = "127.0.0.1:8080"

// React production files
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
	maxItems = 86400 // Maksimal 24 jam data per detik
)

func main() {
	// Mulai monitoring otomatis.
	go startMonitoring()

	mux := http.NewServeMux()

	// API
	mux.HandleFunc("/api/metrics", metricsHandler)
	mux.HandleFunc("/api/history", historyHandler)

	// React frontend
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
			// Biarkan browser menangani route React.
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

	url := "http://" + address
	log.Printf("Use To VPS berjalan di %s", url)

	go func() {
		time.Sleep(300 * time.Millisecond)
		if err := openBrowser(url); err != nil {
			log.Printf("Buka browser secara manual: %s", url)
		}
	}()

	server := &http.Server{
		Handler: mux,
	}

	if err := server.Serve(listener); err != nil &&
		err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

// Monitoring collector
func startMonitoring() {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	// Ambil data pertama langsung.
	collectMetrics()

	for range ticker.C {
		collectMetrics()
	}
}

// Membaca kondisi sistem sebenarnya.
func collectMetrics() {
	var result Metrics

	// RAM
	ram, err := mem.VirtualMemory()
	if err == nil {
		result.RAM = Resource{
			Usage:  ram.UsedPercent,
			Used:   fmt.Sprintf("%.1f GB", float64(ram.Used)/1e9),
			Total:  fmt.Sprintf("%.1f GB", float64(ram.Total)/1e9),
			Status: "Active",
		}
	}

	// CPU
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

	// GPU: hanya membaca NVIDIA yang didukung nvidia-smi.
	result.GPU = readGPU()

	// Storage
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

// Deteksi GPU aktual.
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

// API: kondisi resource terbaru.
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

// API: histori grafik.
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

func openBrowser(url string) error {
	var command *exec.Cmd

	switch runtime.GOOS {
	case "windows":
		command = exec.Command(
			"rundll32",
			"url.dll,FileProtocolHandler",
			url,
		)
	case "darwin":
		command = exec.Command("open", url)
	default:
		command = exec.Command("xdg-open", url)
	}

	if err := command.Start(); err != nil {
		return err
	}

	return command.Process.Release()
}
