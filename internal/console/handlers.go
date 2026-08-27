package console

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/go-chi/chi/v5"
)

func (s *Server) Routes() http.Handler {
	s.router = chi.NewRouter()
	s.router.Get("/api/state", s.handleState)
	s.router.Get("/api/audit", s.handleAudit)
	s.router.Get("/api/audit/search", s.handleAuditSearch)
	s.router.Get("/api/records", s.handleRecords)
	s.router.Get("/api/health", s.handleHealth)
	s.router.Get("/api/sections", s.handleSections)
	s.router.Get("/api/section/{id}", s.handleSectionDetail)
	s.router.Get("/api/export", s.handleExport)
	s.router.Post("/api/temp/curve", s.handleTempCurve)
	s.router.Post("/api/temp/alarm", s.handleTempAlarm)
	s.router.Post("/api/roller/start", s.handleRollerStart)
	s.router.Post("/api/roller/gap", s.handleRollerGap)
	s.router.Post("/api/roller/recalibrate", s.handleRollerRecalibrate)
	s.router.Post("/api/burner/air", s.handleBurnerAir)
	s.router.Post("/api/burner/ignite", s.handleBurnerIgnite)
	s.router.Post("/api/burner/relight", s.handleBurnerRelight)
	s.router.Post("/api/burner/flame", s.handleBurnerFlame)
	s.router.Post("/api/burner/adjust", s.handleBurnerAdjust)
	s.router.Post("/api/glaze/start", s.handleGlazeStart)
	s.router.Post("/api/glaze/retry", s.handleGlazeRetry)
	s.router.Post("/api/glaze/recalibrate", s.handleGlazeRecalibrate)
	s.router.Post("/api/dryer/done", s.handleDryerDone)
	s.router.Post("/api/dryer/reset", s.handleDryerReset)
	s.router.Post("/api/conv/feed", s.handleConvFeed)
	s.router.Post("/api/conv/refill", s.handleConvRefill)
	s.router.Post("/api/kiln/extend", s.handleKilnExtend)
	s.router.Post("/api/kiln/gap", s.handleKilnGap)
	s.router.Post("/api/sensor/update", s.handleSensorUpdate)
	s.router.Post("/api/sensor/calibrate", s.handleSensorCalibrate)
	s.router.Post("/api/exhaust/start", s.handleExhaustStart)
	s.router.Post("/api/exhaust/stop", s.handleExhaustStop)
	s.router.Post("/api/plan/apply", s.handlePlanApply)
	s.router.Post("/api/plan/run", s.handlePlanRun)
	s.router.Post("/api/audit/compact", s.handleAuditCompact)
	s.router.Post("/api/shutdown", s.handleShutdown)
	s.router.Post("/api/reset", s.handleReset)
	s.router.Get("/", s.handleOverviewPage)
	s.router.Get("/overview.html", s.handleOverviewPage)
	s.router.Get("/operations.html", s.handleOperationsPage)
	s.router.Get("/records.html", s.handleRecordsPage)
	return s.router
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.buildState())
}

func (s *Server) handleAudit(w http.ResponseWriter, r *http.Request) {
	entries, err := s.auditCtl.Recent(100)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, entries)
}

func (s *Server) handleRecords(w http.ResponseWriter, r *http.Request) {
	entries, err := s.auditCtl.List()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"state": s.buildState(), "audit": entries})
}

func (s *Server) handleOverviewPage(w http.ResponseWriter, r *http.Request) {
	s.servePage(w, r, "overview.html")
}

func (s *Server) handleOperationsPage(w http.ResponseWriter, r *http.Request) {
	s.servePage(w, r, "operations.html")
}

func (s *Server) handleRecordsPage(w http.ResponseWriter, r *http.Request) {
	s.servePage(w, r, "records.html")
}

func (s *Server) servePage(w http.ResponseWriter, r *http.Request, name string) {
	path := filepath.Join(s.cfg.WebDir, name)
	data, err := os.ReadFile(path)
	if err != nil {
		http.Error(w, "page not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(data)
}

func readBody(r *http.Request, out any) error {
	data, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, out)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
