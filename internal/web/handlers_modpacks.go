package web

import (
	"io"
	"net/http"
	"os"
)

func (s *Server) handleInstallModpackURL(w http.ResponseWriter, r *http.Request) {
	var body struct {
		URL string `json:"url"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	job, err := s.App.StartImportModpack(body.URL, false)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"job": job.Snapshot(false)})
}

func (s *Server) handleImportModpackFile(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 512<<20)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	defer file.Close()
	tmp, err := os.CreateTemp("", "amcl-modpack-*.zip")
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	name := tmp.Name()
	if _, err := io.Copy(tmp, file); err != nil {
		_ = tmp.Close()
		_ = os.Remove(name)
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(name)
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	job, err := s.App.StartImportModpack(name, true)
	if err != nil {
		_ = os.Remove(name)
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"job": job.Snapshot(false)})
}
