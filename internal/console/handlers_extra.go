package console

import (
	"fmt"
	"net/http"
	"strconv"

	"kilnfiring/internal/event"
	"kilnfiring/internal/temp"
)

type curveRequest struct {
	SoakTemp    float64 `json:"soak_temp"`
	SoakMinutes float64 `json:"soak_minutes"`
	PreheatTemp float64 `json:"preheat_temp"`
}

func (s *Server) handleTempCurve(w http.ResponseWriter, r *http.Request) {
	var request curveRequest
	if err := readBody(r, &request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if request.SoakTemp <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "soak_temp must be positive"})
		return
	}
	curve := temp.Curve{SoakTemp: request.SoakTemp, SoakMinutes: request.SoakMinutes, PreheatTemp: request.PreheatTemp}
	s.tempCtl.SetCurve(curve)
	if err := s.tempCtl.PersistCurve(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "soak_temp": request.SoakTemp})
}

type alarmRequest struct {
	Raise  bool   `json:"raise"`
	Reason string `json:"reason"`
}

func (s *Server) handleTempAlarm(w http.ResponseWriter, r *http.Request) {
	var request alarmRequest
	if err := readBody(r, &request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if request.Raise {
		s.tempCtl.RaiseAlarm(request.Reason)
	} else {
		s.tempCtl.ClearAlarm()
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

type rollerStartRequest struct {
	Curve curveRequest `json:"curve"`
}

func (s *Server) handleRollerStart(w http.ResponseWriter, r *http.Request) {
	var request rollerStartRequest
	if err := readBody(r, &request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if request.Curve.SoakTemp <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "curve.soak_temp must be positive"})
		return
	}
	curve := temp.Curve{SoakTemp: request.Curve.SoakTemp, SoakMinutes: request.Curve.SoakMinutes, PreheatTemp: request.Curve.PreheatTemp}
	s.tempCtl.SetCurve(curve)
	if err := s.rollerCtl.Start(); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

type gapRequest struct {
	Confirmed bool `json:"confirmed"`
}

func (s *Server) handleRollerGap(w http.ResponseWriter, r *http.Request) {
	var request gapRequest
	if err := readBody(r, &request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := s.rollerCtl.ConfirmGap(request.Confirmed); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	s.recordAudit("gap-confirmed", "roller", strconv.FormatBool(request.Confirmed))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

type gainRequest struct {
	Gain float64 `json:"gain"`
}

func (s *Server) handleRollerRecalibrate(w http.ResponseWriter, r *http.Request) {
	var request gainRequest
	if err := readBody(r, &request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := s.rollerCtl.Recalibrate(request.Gain); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	s.bus.Publish(event.TopicGainChanged, request.Gain)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleBurnerAir(w http.ResponseWriter, r *http.Request) {
	if err := s.burnerCtl.AirOpen(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	s.recordAudit("air-open", "burner", "")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleBurnerIgnite(w http.ResponseWriter, r *http.Request) {
	if err := s.burnerCtl.Ignite(); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleBurnerRelight(w http.ResponseWriter, r *http.Request) {
	if !s.tempCtl.RelightAllowed() {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "ignition interlock is held"})
		return
	}
	if err := s.burnerCtl.Relight(); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	s.recordAudit("relight", "burner", "")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

type flameRequest struct {
	Active bool `json:"active"`
}

func (s *Server) handleBurnerFlame(w http.ResponseWriter, r *http.Request) {
	var request flameRequest
	if err := readBody(r, &request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := s.burnerCtl.FlameAlarm(request.Active); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	s.recordAudit("flame-alarm", "burner", strconv.FormatBool(request.Active))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

type adjustRequest struct {
	Zone  string  `json:"zone"`
	Power float64 `json:"power"`
}

func (s *Server) handleBurnerAdjust(w http.ResponseWriter, r *http.Request) {
	var request adjustRequest
	if err := readBody(r, &request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := s.burnerCtl.Adjust(request.Zone, request.Power); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	s.recordAudit("burner-adjust", request.Zone, fmt.Sprintf("%.2f", request.Power))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleGlazeStart(w http.ResponseWriter, r *http.Request) {
	if err := s.glazeCtl.Start(); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleGlazeRetry(w http.ResponseWriter, r *http.Request) {
	if err := s.glazeCtl.StartRetry(); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

type densityRequest struct {
	Density float64 `json:"density"`
}

func (s *Server) handleGlazeRecalibrate(w http.ResponseWriter, r *http.Request) {
	var request densityRequest
	if err := readBody(r, &request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := s.glazeCtl.Recalibrate(request.Density); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	s.recordAudit("density-recalibrated", "glaze", fmt.Sprintf("%.2f", request.Density))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleDryerDone(w http.ResponseWriter, r *http.Request) {
	_ = s.dryerCtl.SetMoisture(0.05)
	s.dryerCtl.MarkDone()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleDryerReset(w http.ResponseWriter, r *http.Request) {
	s.dryerCtl.Reset()
	s.recordAudit("dryer-reset", "dryer", "")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

type feedRequest struct {
	GapMeters float64 `json:"gap_meters"`
}

func (s *Server) handleConvFeed(w http.ResponseWriter, r *http.Request) {
	var request feedRequest
	if err := readBody(r, &request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := s.convCtl.Feed(request.GapMeters); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleConvRefill(w http.ResponseWriter, r *http.Request) {
	var request feedRequest
	if err := readBody(r, &request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := s.convCtl.Refill(request.GapMeters); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

type extendRequest struct {
	SectionID string  `json:"section_id"`
	Zone      string  `json:"zone"`
	Length    float64 `json:"length"`
}

func (s *Server) handleKilnExtend(w http.ResponseWriter, r *http.Request) {
	var request extendRequest
	if err := readBody(r, &request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	section, err := s.kilnReg.Extend(request.SectionID, request.Zone, request.Length)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	s.tempCtl.RefreshZoneMap(s.kilnReg)
	s.bus.Publish(event.TopicSectionExtended, section.ID)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "section": section})
}

type kilnGapRequest struct {
	SectionA string  `json:"section_a"`
	SectionB string  `json:"section_b"`
	Meters   float64 `json:"meters"`
}

func (s *Server) handleKilnGap(w http.ResponseWriter, r *http.Request) {
	var request kilnGapRequest
	if err := readBody(r, &request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := s.kilnReg.SetEntryGap(request.SectionA, request.SectionB, request.Meters); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	s.recordAudit("entry-gap-set", "kiln", fmt.Sprintf("%.2f m", request.Meters))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleShutdown(w http.ResponseWriter, r *http.Request) {
	if err := s.burnerCtl.Shutdown(s.tempCtl.Exhaust()); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	_ = s.rollerCtl.Stop()
	s.recordAudit("shutdown", "kiln", "")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleReset(w http.ResponseWriter, r *http.Request) {
	for _, key := range []string{"temp/curve", "roller/state", "roller/gain", "roller/gap", "glaze/density", "glaze/state", "conv/state", "burner/interlock"} {
		_ = s.store.Delete(key)
	}
	entries, err := s.auditCtl.List()
	if err == nil {
		for _, entry := range entries {
			_ = s.store.Delete("audit/" + entry.ID)
		}
	}
	s.dryerCtl.Reset()
	s.rollerCtl.Reset()
	s.recordAudit("reset", "console", "platform state reset")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

type compactRequest struct {
	Keep int `json:"keep"`
}

func (s *Server) handleAuditCompact(w http.ResponseWriter, r *http.Request) {
	var request compactRequest
	if err := readBody(r, &request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if request.Keep < 1 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "keep must be positive"})
		return
	}
	removed, err := s.auditCtl.Compact(request.Keep)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	s.recordAudit("audit-compacted", "audit", fmt.Sprintf("removed %d", removed))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "removed": removed})
}
