package main

import (
	"bufio"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"photo-video-album/internal/handler"
	"strings"
)

func main() {
	loadDotEnv(".env")

	mediaDir := expandHome(os.Getenv("MEDIA_DIR"))
	if mediaDir == "" {
		mediaDir = "media"
	}
	if info, err := os.Stat(mediaDir); err != nil || !info.IsDir() {
		log.Fatalf("media directory %q does not exist or is not a directory", mediaDir)
	}
	log.Printf("serving media from %s", mediaDir)

	writeKey := os.Getenv("WRITE_KEY")
	if writeKey == "" {
		log.Println("WRITE_KEY not set — write mode disabled")
	}

	h := handler.New(mediaDir, "templates", "cache", writeKey)
	go h.PreGenThumbnails()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", h.Index)
	mux.HandleFunc("GET /year/{year}", h.YearView)
	mux.HandleFunc("GET /album/{year}/{name}", h.Album)
	mux.HandleFunc("GET /thumb/progress", h.ThumbProgress)
	mux.HandleFunc("GET /thumb/{year}/{album}/{file}", h.Thumb)
	mux.HandleFunc("POST /rotate/{year}/{album}/{file}", h.Rotate)
	mux.HandleFunc("POST /delete/{year}/{album}/{file}", h.Delete)
	mux.HandleFunc("POST /exit-write-mode/{year}/{name}", h.ExitWriteMode)
	mux.Handle("GET /media/", http.StripPrefix("/media/", http.FileServer(http.Dir(mediaDir))))

	addr := ":8080"
	log.Printf("listening on http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

// loadDotEnv reads KEY=VALUE lines from path into the process environment.
// Variables already set in the environment take precedence. A missing file is
// not an error.
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		if !os.IsNotExist(err) {
			log.Printf("cannot read %s: %v", path, err)
		}
		return
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		if len(val) >= 2 && (val[0] == '"' || val[0] == '\'') && val[len(val)-1] == val[0] {
			val = val[1 : len(val)-1]
		}
		if _, exists := os.LookupEnv(key); !exists {
			os.Setenv(key, val)
		}
	}
}

// expandHome replaces a leading "~" with the user's home directory.
func expandHome(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, p[1:])
		}
	}
	return p
}
