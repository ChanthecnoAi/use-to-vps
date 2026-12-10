package main

import (
	"embed"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"time"
)

const address = "127.0.0.1:8080"

//go:embed public
var publicFiles embed.FS

func main() {
	staticFiles, err := fs.Sub(publicFiles, "public")
	if err != nil {
		log.Fatal(err)
	}

	listener, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatalf("Gagal menjalankan server di http://%s: %v", address, err)
	}

	url := "http://" + address
	log.Printf("Server berjalan di %s (tekan Ctrl+C untuk berhenti)", url)

	// Listener sudah siap sebelum browser dibuka, sehingga halaman langsung bisa diakses.
	go func() {
		time.Sleep(300 * time.Millisecond)
		if err := openBrowser(url); err != nil {
			log.Printf("Tidak bisa membuka browser otomatis: %v", err)
			log.Printf("Silakan buka %s secara manual", url)
		}
	}()

	server := &http.Server{
		Handler: http.FileServer(http.FS(staticFiles)),
	}
	if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func openBrowser(url string) error {
	var command *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		command = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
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
