package web

import (
	"fmt"
	"net/http"
	"strconv"

	"acovia.net/amcl/internal/core"
)

func (s *Server) handleModSearch(w http.ResponseWriter, r *http.Request) {
	instanceName := r.URL.Query().Get("instance_name")
	provider := r.URL.Query().Get("provider")
	query := r.URL.Query().Get("q")
	if instanceName == "" {
		writeError(w, http.StatusBadRequest, fmt.Errorf("instance_name is required"))
		return
	}
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	result, err := s.App.SearchMods(r.Context(), instanceName, provider, query, offset, limit)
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
	mods, err := s.App.InstalledMods(r.PathValue("name"))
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
	job, err := s.App.StartInstallMod(r.PathValue("name"), body.Provider, body.ProjectID, body.VersionID)
	if err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"job": job.Snapshot(false)})
}

func (s *Server) handleModUpdates(w http.ResponseWriter, r *http.Request) {
	updates, err := s.App.ModUpdates(r.Context(), r.PathValue("name"))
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
	job, err := s.App.StartUpdateMods(r.PathValue("name"), body.Updates, body.Dependencies)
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
	if err := s.App.SetModEnabled(r.PathValue("name"), r.PathValue("filename"), *body.Enabled); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleDeleteMod(w http.ResponseWriter, r *http.Request) {
	if err := s.App.RemoveMod(r.PathValue("name"), r.PathValue("filename")); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
