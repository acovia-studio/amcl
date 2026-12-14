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
	mux.HandleFunc("GET /api/mods/search", s.handleModSearch)
	mux.HandleFunc("GET /api/instances/{id}/mods", s.handleListMods)
	mux.HandleFunc("GET /api/instances/{id}/mods/updates", s.handleModUpdates)
	mux.HandleFunc("POST /api/instances/{id}/mods", s.handleInstallMod)
	mux.HandleFunc("POST /api/instances/{id}/mods/update", s.handleUpdateMods)
	mux.HandleFunc("PATCH /api/instances/{id}/mods/{filename}", s.handleUpdateMod)
	mux.HandleFunc("DELETE /api/instances/{id}/mods/{filename}", s.handleDeleteMod)
	mux.HandleFunc("GET /api/java", s.handleJava)
	mux.HandleFunc("GET /api/settings", s.handleGetSettings)
	mux.HandleFunc("PUT /api/settings", s.handlePutSettings)
	mux.HandleFunc("POST /api/settings", s.handlePutSettings)
	mux.HandleFunc("PUT /api/data-dir", s.handleSetDataDir)

	mux.HandleFunc("GET /api/instances", s.handleListInstances)
	mux.HandleFunc("POST /api/instances", s.handleCreateInstance)
	mux.HandleFunc("GET /api/instances/{id}", s.handleGetInstance)
	mux.HandleFunc("PUT /api/instances/{id}", s.handleUpdateInstance)
	mux.HandleFunc("DELETE /api/instances/{id}", s.handleDeleteInstance)
	mux.HandleFunc("POST /api/instances/{id}/install", s.handleInstall)
	mux.HandleFunc("POST /api/instances/{id}/launch", s.handleLaunch)
	mux.HandleFunc("POST /api/instances/{id}/stop", s.handleStop)
	mux.HandleFunc("POST /api/instances/{id}/open", s.handleOpenInstance)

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

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "version": app.Version})
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.App.State())
}

func (s *Server) handleVersions(w http.ResponseWriter, r *http.Request) {
	all := r.URL.Query().Get("all")
	includeAll := all == "1" || all == "true"
	versions, err := s.App.Versions(r.Context(), includeAll)
	if err != nil {
		writeError(w, http.StatusBadGateway, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"versions": versions, "all": includeAll})
}

func (s *Server) handleLoaders(w http.ResponseWriter, r *http.Request) {
	loader := r.PathValue("loader")
	version := r.PathValue("version")
	versions, err := s.App.LoaderVersions(r.Context(), loader, version)
	if err != nil {
		writeError(w, http.StatusBadGateway, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"versions": versions})
}

func (s *Server) handleModSearch(w http.ResponseWriter, r *http.Request) {
	instanceID := r.URL.Query().Get("instance_id")
	provider := r.URL.Query().Get("provider")
	query := r.URL.Query().Get("q")
	if instanceID == "" {
		writeError(w, http.StatusBadRequest, fmt.Errorf("instance_id is required"))
		return
	}
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	result, err := s.App.SearchMods(r.Context(), instanceID, provider, query, offset, limit)
	if err != nil {
		writeError(w, http.StatusBadGateway, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"projects": result.Projects,
		"total":    result.Total,
		"offset":   result.Offset,
		"limit":    result.Limit,
	})
}

func (s *Server) handleListMods(w http.ResponseWriter, r *http.Request) {
	mods, err := s.App.InstalledMods(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"mods": mods})
}

func (s *Server) handleInstallMod(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Provider  string `json:"provider"`
		ProjectID string `json:"project_id"`
		VersionID string `json:"version_id"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if body.ProjectID == "" {
		writeError(w, http.StatusBadRequest, fmt.Errorf("project_id is required"))
		return
	}
	job, err := s.App.StartInstallMod(r.PathValue("id"), body.Provider, body.ProjectID, body.VersionID)
	if err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"job": job.Snapshot(false)})
}

func (s *Server) handleModUpdates(w http.ResponseWriter, r *http.Request) {
	updates, err := s.App.ModUpdates(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadGateway, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"updates": updates})
}

func (s *Server) handleUpdateMods(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Updates      []core.ModUpdate `json:"updates"`
		Dependencies bool             `json:"dependencies"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	job, err := s.App.StartUpdateMods(r.PathValue("id"), body.Updates, body.Dependencies)
	if err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"job": job.Snapshot(false)})
}

func (s *Server) handleUpdateMod(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Enabled *bool `json:"enabled"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if body.Enabled == nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("enabled is required"))
		return
	}
	if err := s.App.SetModEnabled(r.PathValue("id"), r.PathValue("filename"), *body.Enabled); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleDeleteMod(w http.ResponseWriter, r *http.Request) {
	if err := s.App.RemoveMod(r.PathValue("id"), r.PathValue("filename")); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleJava(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"javas": s.App.Javas()})
}

func (s *Server) writeSettings(w http.ResponseWriter) {
	info := s.App.DataDirInfo()
	writeJSON(w, http.StatusOK, map[string]any{
		"config":           s.App.Store.Config(),
		"data_dir":         s.App.Store.DataDir(),
		"default_data_dir": info.Default,
		"data_dir_source":  info.Source,
	})
}

func (s *Server) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	s.writeSettings(w)
}

func (s *Server) handleSetDataDir(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Path string `json:"path"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	info, restart, err := s.App.SetDataDir(body.Path)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"data_dir":         info.Path,
		"default_data_dir": info.Default,
		"data_dir_source":  info.Source,
		"restart_required": restart,
	})
}

func (s *Server) handlePutSettings(w http.ResponseWriter, r *http.Request) {
	var config core.Config
	if err := decodeJSON(r, &config); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.App.UpdateConfig(config); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.writeSettings(w)
}

func (s *Server) handleListInstances(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"instances": s.App.InstanceViews()})
}

func (s *Server) handleCreateInstance(w http.ResponseWriter, r *http.Request) {
	var instance core.Instance
	if err := decodeJSON(r, &instance); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	created, err := s.App.CreateInstance(instance)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	view, err := s.App.InstanceView(created.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"instance": view})
}

func (s *Server) handleGetInstance(w http.ResponseWriter, r *http.Request) {
	view, err := s.App.InstanceView(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"instance": view})
}

func (s *Server) handleUpdateInstance(w http.ResponseWriter, r *http.Request) {
	var instance core.Instance
	if err := decodeJSON(r, &instance); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	instance.ID = r.PathValue("id")
	updated, err := s.App.UpdateInstance(instance)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	view, err := s.App.InstanceView(updated.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"instance": view})
}

func (s *Server) handleDeleteInstance(w http.ResponseWriter, r *http.Request) {
	files := r.URL.Query().Get("files")
	deleteFiles := files == "1" || files == "true"
	if err := s.App.DeleteInstance(r.PathValue("id"), deleteFiles); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleInstall(w http.ResponseWriter, r *http.Request) {
	job, err := s.App.StartInstall(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"job": job.Snapshot(false)})
}

func (s *Server) handleLaunch(w http.ResponseWriter, r *http.Request) {
	var body struct {
		AccountID string `json:"account_id"`
	}
	if r.ContentLength > 0 {
		if err := decodeJSON(r, &body); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
	}
	job, err := s.App.StartLaunch(r.PathValue("id"), body.AccountID)
	if err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"job": job.Snapshot(false)})
}

func (s *Server) handleOpenInstance(w http.ResponseWriter, r *http.Request) {
	if err := s.App.OpenInstanceDir(r.PathValue("id")); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleStop(w http.ResponseWriter, r *http.Request) {
	if err := s.App.StopInstance(r.PathValue("id")); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleAccounts(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"accounts": s.App.AccountViews()})
}

func (s *Server) handleOfflineAccount(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	account, err := s.App.AddOfflineAccount(body.Name)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"account": account})
}

func (s *Server) handleMicrosoftLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ClientID string `json:"client_id"`
	}
	if r.ContentLength > 0 {
		if err := decodeJSON(r, &body); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
	}
	job, err := s.App.StartMicrosoftLogin(body.ClientID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"job": job.Snapshot(false)})
}

func (s *Server) handleDeleteAccount(w http.ResponseWriter, r *http.Request) {
	if err := s.App.Store.DeleteAccount(r.PathValue("id")); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleDefaultAccount(w http.ResponseWriter, r *http.Request) {
	if err := s.App.Store.SetDefaultAccount(r.PathValue("id")); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleJobs(w http.ResponseWriter, r *http.Request) {
	withLogs := r.URL.Query().Get("logs") == "1"
	limit := 50
	if value := r.URL.Query().Get("limit"); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"jobs": s.App.Jobs.Snapshots(withLogs, limit)})
}

func (s *Server) handleJob(w http.ResponseWriter, r *http.Request) {
	job, ok := s.App.Jobs.Get(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, fmt.Errorf("job not found"))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"job": job.Snapshot(true)})
}

func (s *Server) handleCancelJob(w http.ResponseWriter, r *http.Request) {
	if !s.App.Jobs.Cancel(r.PathValue("id")) {
		writeError(w, http.StatusNotFound, fmt.Errorf("job not found"))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming is not supported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	channel, cancel := s.App.Hub.Subscribe()
	defer cancel()

	fmt.Fprint(w, "retry: 2000\n\n")
	fmt.Fprint(w, "event: ready\ndata: {\"ok\":true}\n\n")
	flusher.Flush()

	heartbeat := time.NewTicker(15 * time.Second)
	defer heartbeat.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-heartbeat.C:
			if _, err := fmt.Fprint(w, ": ping\n\n"); err != nil {
				return
			}
			flusher.Flush()
		case data, ok := <-channel:
			if !ok {
				return
			}
			if _, err := fmt.Fprintf(w, "data: %s\n\n", data); err != nil {
				return
			}
			flusher.Flush()
		}
	}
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

func Run(ctx context.Context, application *app.App, address string, port int, open bool) error {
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
