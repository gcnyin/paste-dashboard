package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Expiration durations from query param key.
var expireDurations = map[string]*time.Duration{
	"1h":   ptr(time.Hour),
	"1d":   ptr(24 * time.Hour),
	"7d":   ptr(7 * 24 * time.Hour),
	"30d":  ptr(30 * 24 * time.Hour),
	"never": nil,
}

func ptr(d time.Duration) *time.Duration { return &d }

// --- JSON helpers ---

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// --- Handlers ---

func handleCreatePaste(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title     string `json:"title"`
		Body      string `json:"body"`
		ExpiresIn string `json:"expires_in"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "Invalid JSON body")
		return
	}

	body := strings.TrimSpace(req.Body)
	if body == "" {
		writeError(w, 400, "body is required")
		return
	}

	title := strings.TrimSpace(req.Title)
	if req.ExpiresIn == "" {
		req.ExpiresIn = "never"
	}

	var expiresAt *string
	if d, ok := expireDurations[req.ExpiresIn]; ok && d != nil {
		t := time.Now().UTC().Add(*d).Format(time.RFC3339)
		expiresAt = &t
	}

	id, err := createPaste(title, body, expiresAt)
	if err != nil {
		log.Printf("createPaste: %v", err)
		writeError(w, 500, "Failed to create paste")
		return
	}

	writeJSON(w, 201, map[string]int64{"id": id})
}

func handleGetPaste(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeError(w, 400, "Invalid paste ID")
		return
	}

	paste, err := getPaste(id)
	if err != nil {
		log.Printf("getPaste(%d): %v", id, err)
		writeError(w, 500, "Internal error")
		return
	}
	if paste == nil {
		writeError(w, 404, "Not found or expired")
		return
	}

	writeJSON(w, 200, paste)
}

func handleDeletePaste(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeError(w, 400, "Invalid paste ID")
		return
	}

	if err := deletePaste(id); err != nil {
		writeError(w, 404, "Not found")
		return
	}

	writeJSON(w, 200, map[string]string{"status": "deleted"})
}

func handleListPastes(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	perPage := 20
	search := strings.TrimSpace(r.URL.Query().Get("search"))

	result, err := listPastes(page, perPage, search)
	if err != nil {
		log.Printf("listPastes: %v", err)
		writeError(w, 500, "Failed to list pastes")
		return
	}

	// Truncate body for list view
	const maxBodyLen = 200
	for i := range result.Pastes {
		body := result.Pastes[i].Body
		if len(body) > maxBodyLen {
			result.Pastes[i].Body = body[:maxBodyLen] + "…"
		}
	}

	writeJSON(w, 200, result)
}

// --- Frontend static file serving ---

// spaFileSystem wraps an http.FileSystem to serve index.html for any path
// that doesn't correspond to an existing file (SPA fallback).
type spaFileSystem struct {
	fs http.FileSystem
}

func (s *spaFileSystem) Open(name string) (http.File, error) {
	f, err := s.fs.Open(name)
	if os.IsNotExist(err) {
		return s.fs.Open("index.html")
	}
	return f, err
}

func findDist() string {
	// Priority: 1) same dir as binary, 2) ../frontend/dist (dev)
	execPath, _ := os.Executable()
	for _, dir := range []string{
		filepath.Join(filepath.Dir(execPath), "dist"),
		filepath.Join(filepath.Dir(execPath), "..", "frontend", "dist"),
	} {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return dir
		}
	}
	// Fallback: CWD
	if info, err := os.Stat("dist"); err == nil && info.IsDir() {
		return "dist"
	}
	return ""
}

// getLocalIPs returns all non-loopback IPv4 addresses of the host.
func getLocalIPs() []string {
	var ips []string
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		log.Printf("Warning: could not enumerate network interfaces: %v", err)
		return nil
	}
	for _, a := range addrs {
		if ipnet, ok := a.(*net.IPNet); ok && !ipnet.IP.IsLoopback() && ipnet.IP.To4() != nil {
			ips = append(ips, ipnet.IP.String())
		}
	}
	return ips
}

// --- Main ---

func main() {
	// Resolve frontend dist path
	frontendDist := findDist()

	// Database
	var err error
	db, err = openDB()
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	if err := initDB(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	log.Println("Database initialized")

	// Clean expired on startup
	if err := cleanExpiredPastes(); err != nil {
		log.Printf("Cleanup on startup: %v", err)
	}

	// Background cleanup every 10 minutes
	go func() {
		ticker := time.NewTicker(10 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			if err := cleanExpiredPastes(); err != nil {
				log.Printf("Cleanup error: %v", err)
			}
		}
	}()

	// --- Routes ---
	mux := http.NewServeMux()

	// API routes
	mux.HandleFunc("POST /api/pastes", handleCreatePaste)
	mux.HandleFunc("GET /api/pastes/{id}", handleGetPaste)
	mux.HandleFunc("DELETE /api/pastes/{id}", handleDeletePaste)
	mux.HandleFunc("GET /api/pastes", handleListPastes)

	// Static assets: serve ../frontend/dist/ as the root.
	// The spaFileSystem handles SPA fallback.
	if _, err := os.Stat(frontendDist); err == nil {
		log.Printf("Serving frontend from: %s", frontendDist)
		fileServer := http.FileServer(&spaFileSystem{http.Dir(frontendDist)})
		mux.Handle("GET /", fileServer)
	} else {
		log.Printf("Frontend dist not found at %s; API only", frontendDist)
		mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, "Paste Dashboard API — frontend not built")
		})
	}

	// Determine port from environment variable PORT, defaulting to 6001
	port := os.Getenv("PORT")
	if port == "" {
		port = "6001"
	}
	addr := ":" + port

	// Print listening addresses
	log.Printf("Paste Dashboard listening on port %s", port)
	log.Printf("  http://localhost:%s", port)
	if host, _, _ := net.SplitHostPort(addr); host == "" || host == "0.0.0.0" {
		// Binding to 0.0.0.0 — show all network interfaces
		if ips := getLocalIPs(); len(ips) > 0 {
			log.Println("Available on:")
			for _, ip := range ips {
				log.Printf("  http://%s:%s", ip, port)
			}
		}
	} else {
		log.Printf("  http://%s%s", host, addr)
	}

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
