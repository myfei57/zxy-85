package console

import (
	"errors"
	"fmt"
	"os"

	"github.com/go-chi/chi/v5"

	"kilnfiring/internal/audit"
	"kilnfiring/internal/burner"
	"kilnfiring/internal/cfg"
	"kilnfiring/internal/conv"
	"kilnfiring/internal/dryer"
	"kilnfiring/internal/event"
	"kilnfiring/internal/glaze"
	"kilnfiring/internal/kiln"
	"kilnfiring/internal/plan"
	"kilnfiring/internal/roller"
	"kilnfiring/internal/sensor"
	"kilnfiring/internal/store"
	"kilnfiring/internal/temp"
)

type Server struct {
	cfg       cfg.Config
	store     *store.Store
	bus       *event.Bus
	sensors   *sensor.Registry
	kilnReg   *kiln.Registry
	planReg   *plan.Registry
	tempCtl   *temp.Controller
	rollerCtl *roller.Controller
	burnerCtl *burner.Controller
	dryerCtl  *dryer.Controller
	glazeCtl  *glaze.Controller
	convCtl   *conv.Controller
	auditCtl  *audit.Controller
	router    *chi.Mux
	scheduler *Scheduler
	executor  *plan.Executor
}

func New(config cfg.Config) (*Server, error) {
	st, err := store.New(config.DataDir)
	if err != nil {
		return nil, fmt.Errorf("open store: %w", err)
	}
	bus := event.New()
	sensors := sensor.NewRegistry()
	kilnReg := kiln.NewRegistry()
	planReg := plan.NewRegistry()
	tempCtl := temp.NewController(st, sensors, bus)
	rollerCtl := roller.NewController(st, tempCtl)
	dryerCtl := dryer.NewController(st, bus)
	glazeCtl := glaze.NewController(st, dryerCtl, bus)
	convCtl := conv.NewController(st, rollerCtl, bus)
	burnerCtl := burner.NewController(st, bus, tempCtl.Gas())
	auditCtl := audit.NewController(st)
	server := &Server{
		cfg:       config,
		store:     st,
		bus:       bus,
		sensors:   sensors,
		kilnReg:   kilnReg,
		planReg:   planReg,
		tempCtl:   tempCtl,
		rollerCtl: rollerCtl,
		burnerCtl: burnerCtl,
		dryerCtl:  dryerCtl,
		glazeCtl:  glazeCtl,
		convCtl:   convCtl,
		auditCtl:  auditCtl,
	}
	server.scheduler = newScheduler(server)
	server.executor = plan.NewExecutor(planReg, plan.FiringComponents{
		Dryer:  dryerCtl,
		Glaze:  glazeCtl,
		Feed:   convCtl,
		Roller: rollerCtl,
		Burner: burnerCtl,
	})
	tempCtl.SetGainSource(rollerCtl)
	burnerCtl.SetTempCtl(tempCtl)
	server.wire()
	server.restore()
	server.seed()
	return server, nil
}

func (s *Server) Start() {
	s.scheduler.Start()
}

func (s *Server) Stop() {
	s.scheduler.Stop()
}

func (s *Server) restore() {
	if err := s.tempCtl.RestoreCurve(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return
	}
}

func (s *Server) wire() {
	s.bus.Subscribe(event.TopicAlarmRaised, func(topic string, payload any) {
		s.burnerCtl.SetLatchPower(true)
		s.recordAudit("alarm-raised", "burner", fmt.Sprint(payload))
	})
	s.bus.Subscribe(event.TopicAlarmCleared, func(topic string, payload any) {
		s.burnerCtl.SetLatchPower(s.tempCtl.LatchHeld())
		s.recordAudit("alarm-cleared", "burner", "temperature latch released")
	})
	s.bus.Subscribe(event.TopicTempCurveDurable, func(topic string, payload any) {
		s.recordAudit("curve-durable", "temp", "temperature curve persisted")
	})
	s.bus.Subscribe(event.TopicZoneMapChanged, func(topic string, payload any) {
		s.burnerCtl.RefreshMap(s.tempCtl.ZoneMap())
		s.recordAudit("zone-map-refreshed", "temp", "zone sensor map rebuilt")
	})
	s.bus.Subscribe(event.TopicSectionExtended, func(topic string, payload any) {
		s.recordAudit("section-extended", "kiln", fmt.Sprint(payload))
	})
	s.bus.Subscribe(event.TopicGainChanged, func(topic string, payload any) {
		s.recordAudit("gain-changed", "roller", fmt.Sprint(payload))
	})
	s.bus.Subscribe(event.TopicBurnerIgnited, func(topic string, payload any) {
		s.recordAudit("burner-ignited", "burner", "")
	})
	s.bus.Subscribe(event.TopicDryerDone, func(topic string, payload any) {
		s.recordAudit("dryer-done", "dryer", "")
	})
	s.bus.Subscribe(event.TopicGlazeStarted, func(topic string, payload any) {
		s.recordAudit("glaze-started", "glaze", "")
	})
	s.bus.Subscribe(event.TopicFeedMoved, func(topic string, payload any) {
		s.recordAudit("feed-moved", "conv", fmt.Sprint(payload))
	})
}

func (s *Server) seed() {
	count, err := s.auditCtl.Count()
	if err != nil || count > 0 {
		return
	}
	_, _ = s.kilnReg.Extend("sec-1", "z1", 12)
	_, _ = s.kilnReg.Extend("sec-2", "z2", 12)
	_, _ = s.kilnReg.Extend("sec-3", "z3", 12)
	s.tempCtl.RefreshZoneMap(s.kilnReg)
	s.sensors.Update("sensor-t1", "z1", 1176)
	s.sensors.Update("sensor-t2", "z2", 1182)
	s.sensors.Update("sensor-t3", "z3", 1179)
	s.sensors.Update("sensor-density", "glaze", 1.36)
	s.sensors.Update("sensor-speed", "roller", 1.2)
	s.sensors.Update("sensor-gap", "conv", 0.25)
	s.sensors.Calibrate("sensor-t1", sensor.Calibration{Offset: 0, Gain: 1})
	s.sensors.Calibrate("sensor-t2", sensor.Calibration{Offset: 0, Gain: 1})
	s.sensors.Calibrate("sensor-t3", sensor.Calibration{Offset: 0, Gain: 1})
	s.tempCtl.SetCurve(temp.Curve{SoakTemp: 1180, SoakMinutes: 45, PreheatTemp: 860})
	_, _ = s.auditCtl.Record("system", "console", "kiln platform initialized")
}

func (s *Server) recordAudit(action, target, detail string) {
	_, _ = s.auditCtl.Record(action, target, detail)
}
