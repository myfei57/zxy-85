package console

import (
	"net/http"
	"strings"
)

func (s *Server) handleAuditSearch(w http.ResponseWriter, r *http.Request) {
	action := strings.ToLower(r.URL.Query().Get("action"))
	target := strings.ToLower(r.URL.Query().Get("target"))
	entries, err := s.auditCtl.List()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	filtered := make([]any, 0, len(entries))
	for _, entry := range entries {
		if action != "" && strings.ToLower(entry.Action) != action {
			continue
		}
		if target != "" && strings.ToLower(entry.Target) != target {
			continue
		}
		filtered = append(filtered, entry)
	}
	writeJSON(w, http.StatusOK, filtered)
}
