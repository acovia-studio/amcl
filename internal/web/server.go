package web

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"

	"acovia.net/amcl/internal/app"
	"acovia.net/amcl/internal/core"
	"acovia.net/amcl/internal/record"
)

//go:embed assets/*
var embedded embed.FS

type Server struct {
	App     *app.App
	handler http.Handler
}

func New(application *app.App) *Server {
	server := &Server{App: application}
	server.handler = server.routes()
	return server
}

func (s *Server) Handler() http.Handler {
	return s.handler
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()

	assetFS, err := fs.Sub(embedded, "assets")
	if err != nil {
		panic(err)
	}
	fileServer := http.FileServer(http.FS(assetFS))
	mux.Handle("GET /assets/", http.StripPrefix("/assets/", fileServer))
	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/assets/acovia-hexagon.svg", http.StatusFound)
	})
	mux.HandleFunc("GET /", s.handleIndex)

	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/state", s.handleState)
	mux.HandleFunc("GET /api/versions", s.handleVersions)
	mux.HandleFunc("GET /api/loaders/{loader}/{version}", s.handleLoaders)
	mux.HandleFunc("POST /api/modpacks/install", s.handleInstallModpackURL)
	mux.HandleFunc("POST /api/modpacks/import", s.handleImportModpackFile)
	mux.HandleFunc("GET /api/mods/search", s.handleModSearch)
	mux.HandleFunc("GET /api/instances/{name}/mods", s.handleListMods)
	mux.HandleFunc("GET /api/instances/{name}/mods/updates", s.handleModUpdates)
	mux.HandleFunc("POST /api/instances/{name}/mods", s.handleInstallMod)
	mux.HandleFunc("POST /api/instances/{name}/mods/update", s.handleUpdateMods)
	mux.HandleFunc("PATCH /api/instances/{name}/mods/{filename}", s.handleUpdateMod)
	mux.HandleFunc("DELETE /api/instances/{name}/mods/{filename}", s.handleDeleteMod)
	mux.HandleFunc("GET /api/java", s.handleJava)
	mux.HandleFunc("GET /api/settings", s.handleGetSettings)
	mux.HandleFunc("PUT /api/settings", s.handlePutSettings)
	mux.HandleFunc("POST /api/settings", s.handlePutSettings)
	mux.HandleFunc("PUT /api/data-dir", s.handleSetDataDir)

	mux.HandleFunc("GET /api/instances", s.handleListInstances)
	mux.HandleFunc("POST /api/instances", s.handleCreateInstance)
	mux.HandleFunc("GET /api/instances/{name}", s.handleGetInstance)
	mux.HandleFunc("PUT /api/instances/{name}", s.handleUpdateInstance)
	mux.HandleFunc("DELETE /api/instances/{name}", s.handleDeleteInstance)
	mux.HandleFunc("POST /api/instances/{name}/install", s.handleInstall)
	mux.HandleFunc("POST /api/instances/{name}/launch", s.handleLaunch)
	mux.HandleFunc("POST /api/instances/{name}/stop", s.handleStop)
	mux.HandleFunc("POST /api/instances/{name}/open", s.handleOpenInstance)

	mux.HandleFunc("GET /api/accounts", s.handleAccounts)
	mux.HandleFunc("POST /api/accounts/offline", s.handleOfflineAccount)
	mux.HandleFunc("POST /api/accounts/microsoft", s.handleMicrosoftLogin)
	mux.HandleFunc("DELETE /api/accounts/{id}", s.handleDeleteAccount)
	mux.HandleFunc("POST /api/accounts/{id}/default", s.handleDefaultAccount)

	mux.HandleFunc("GET /api/jobs", s.handleJobs)
	mux.HandleFunc("GET /api/jobs/{id}", s.handleJob)
	mux.HandleFunc("POST /api/jobs/{id}/cancel", s.handleCancelJob)
	mux.HandleFunc("GET /api/events", s.handleEvents)

	return securityHeaders(mux)
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; script-src 'self'; img-src 'self' data:; connect-src 'self'; base-uri 'none'; form-action 'self'")
		if strings.HasPrefix(r.URL.Path, "/assets/") {
			w.Header().Set("Cache-Control", "no-cache")
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	data, err := embedded.ReadFile("assets/index.html")
	if err != nil {
		http.Error(w, "web assets are missing", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]any{"error": err.Error()})
}

func decodeJSON(r *http.Request, target any) error {
	defer r.Body.Close()
	decoder := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("invalid request body: %w", err)
	}
	return nil
}

func Serve(ctx context.Context, application *app.App, address string, port int, open bool) error {
	if address == "" {
		address = core.DefaultWebAddress
	}
	listener, err := net.Listen("tcp", net.JoinHostPort(address, strconv.Itoa(port)))
	if err != nil {
		return fmt.Errorf("listen on %s:%d: %w", address, port, err)
	}
	defer listener.Close()

	host := address
	if host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	url := fmt.Sprintf("http://%s/", net.JoinHostPort(host, strconv.Itoa(listener.Addr().(*net.TCPAddr).Port)))
	record.Info("web console:", url)
	record.Info("data directory:", application.Store.DataDir())
	if !isLoopback(address) {
		record.Warn("the web console is listening on a non-loopback address; anyone who can reach it can launch and delete instances")
	}
	if open {
		go openBrowser(url)
	}

	server := &http.Server{
		Handler:           New(application).Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()
	err = server.Serve(listener)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func isLoopback(address string) bool {
	if address == "localhost" {
		return true
	}
	ip := net.ParseIP(address)
	return ip != nil && ip.IsLoopback()
}

func openBrowser(url string) {
	var command *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		command = exec.Command("open", url)
	case "windows":
		command = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		if _, err := exec.LookPath("xdg-open"); err == nil {
			command = exec.Command("xdg-open", url)
		} else if _, err := exec.LookPath("gio"); err == nil {
			command = exec.Command("gio", "open", url)
		}
	}
	if command != nil {
		_ = command.Start()
	}
}
