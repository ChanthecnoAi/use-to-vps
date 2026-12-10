
package main

import (
	"embed"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os/exec"
	"path"
	"runtime"
	"strings"
	"time"
)

const address = "127.0.0.1:8080"

//go:embed public/dist
var publicFiles embed.FS

func main() {
	staticFiles, err := fs.Sub(publicFiles, "public/dist")
	if err != nil {
		log.Fatal(err)
	}

	fileServer := http.FileServer(http.FS(staticFiles))

	// React SPA fallback
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")

		if name == "" || name == "." {
			name = "index.html"
		}

		if _, err := fs.Stat(staticFiles, name); err != nil {
			if path.Ext(name) != "" {
				http.NotFound(w, r)
				return
			}

			r.URL.Path = "/index.html"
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
		Handler: handler,
	}

	if err := server.Serve(listener); err != nil &&
		err != http.ErrServerClosed {
		log.Fatal(err)
	}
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
