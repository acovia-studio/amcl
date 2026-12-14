package web

import (
	"net/http"

	"acovia.net/amcl/internal/app"
	"acovia.net/amcl/internal/core"
)

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "version": app.Version})
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.App.State())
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
