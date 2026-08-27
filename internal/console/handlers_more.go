package console

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"

	"kilnfiring/internal/plan"
	"kilnfiring/internal/sensor"
)

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "service": "kilnfiring"})
}

func (s *Server) handleSections(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.kilnReg.Sections())
}

func (s *Server) handleSectionDetail(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	section, ok := s.kilnReg.Section(id)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "section not found"})
		return
	}
	writeJSON(w, http.StatusOK, section)
}

func (s *Server) handleExport(w http.ResponseWriter, r *http.Request) {
	entries, err := s.auditCtl.List()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"state": s.buildState(), "audit": entries, "sections": s.kilnReg.Sections()})
}

func (s *Server) handleExhaustStart(w http.ResponseWriter, r *http.Request) {
	s.tempCtl.Exhaust().Start()
	s.recordAudit("exhaust-start", "temp", "")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleExhaustStop(w http.ResponseWriter, r *http.Request) {
	s.tempCtl.Exhaust().Stop()
	s.recordAudit("exhaust-stop", "temp", "")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

type sensorUpdateRequest struct {
	SensorID string  `json:"sensor_id"`
	Zone     string  `json:"zone"`
	Value    float64 `json:"value"`
}

func (s *Server) handleSensorUpdate(w http.ResponseWriter, r *http.Request) {
	var request sensorUpdateRequest
	if err := readBody(r, &request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if request.SensorID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "sensor_id is required"})
		return
	}
	s.sensors.Update(request.SensorID, request.Zone, request.Value)
	s.recordAudit("sensor-updated", request.SensorID, fmt.Sprintf("%.1f", request.Value))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

type calibrateRequest struct {
	SensorID string  `json:"sensor_id"`
	Offset   float64 `json:"offset"`
	Gain     float64 `json:"gain"`
}

func (s *Server) handleSensorCalibrate(w http.ResponseWriter, r *http.Request) {
	var request calibrateRequest
	if err := readBody(r, &request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if request.SensorID == "" || request.Gain <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "sensor_id and a positive gain are required"})
		return
	}
	s.sensors.Calibrate(request.SensorID, sensor.Calibration{Offset: request.Offset, Gain: request.Gain})
	s.recordAudit("sensor-calibrated", request.SensorID, fmt.Sprintf("gain %.2f offset %.2f", request.Gain, request.Offset))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

type planApplyRequest struct {
	Steps []string `json:"steps"`
}

func (s *Server) handlePlanApply(w http.ResponseWriter, r *http.Request) {
	var request planApplyRequest
	if err := readBody(r, &request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := s.planReg.SetSteps(request.Steps); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	s.recordAudit("plan-applied", "plan", fmt.Sprint(request.Steps))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handlePlanRun(w http.ResponseWriter, r *http.Request) {
	steps := s.planReg.Steps()
	if len(steps) == 0 {
		steps = []string{plan.StepDry, plan.StepGlaze, plan.StepFeed, plan.StepRoll, plan.StepFire}
	}
	if err := s.executor.Execute(steps); err != nil {
		writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "steps": steps})
}
