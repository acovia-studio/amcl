package web

import (
	"net/http"

	"acovia.net/amcl/internal/core"
)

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
	view, err := s.App.InstanceView(created.Name)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"instance": view})
}

func (s *Server) handleGetInstance(w http.ResponseWriter, r *http.Request) {
	view, err := s.App.InstanceView(r.PathValue("name"))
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
	updated, err := s.App.UpdateInstance(r.PathValue("name"), instance)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	view, err := s.App.InstanceView(updated.Name)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"instance": view})
}

func (s *Server) handleDeleteInstance(w http.ResponseWriter, r *http.Request) {
	files := r.URL.Query().Get("files")
	deleteFiles := files == "1" || files == "true"
	if err := s.App.DeleteInstance(r.PathValue("name"), deleteFiles); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleInstall(w http.ResponseWriter, r *http.Request) {
	job, err := s.App.StartInstall(r.PathValue("name"))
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
	job, err := s.App.StartLaunch(r.PathValue("name"), body.AccountID)
	if err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"job": job.Snapshot(false)})
}

func (s *Server) handleOpenInstance(w http.ResponseWriter, r *http.Request) {
	if err := s.App.OpenInstanceDir(r.PathValue("name")); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleStop(w http.ResponseWriter, r *http.Request) {
	if err := s.App.StopInstance(r.PathValue("name")); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
