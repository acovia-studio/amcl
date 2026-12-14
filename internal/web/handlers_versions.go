package web

import "net/http"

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
