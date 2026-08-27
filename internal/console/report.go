package console

import (
	"time"

	"kilnfiring/internal/kiln"
	"kilnfiring/internal/plan"
	"kilnfiring/internal/sensor"
	"kilnfiring/internal/temp"
)

type State struct {
	ActiveCurve         temp.Curve                    `json:"active_curve"`
	Curve               temp.Curve                    `json:"curve"`
	Alarm               string                        `json:"alarm"`
	RollerRunning       bool                          `json:"roller_running"`
	RollerCurve         float64                       `json:"roller_curve"`
	RollerGain          float64                       `json:"roller_gain"`
	RollerSpeed         float64                       `json:"roller_speed"`
	GapConfirmed        bool                          `json:"gap_confirmed"`
	BurnerIgnited       bool                          `json:"burner_ignited"`
	BurnerPower         float64                       `json:"burner_power"`
	BurnerLowPower      bool                          `json:"burner_low_power"`
	BurnerInterlock     bool                          `json:"burner_interlock"`
	AirEstablished      bool                          `json:"air_established"`
	GasOpen             bool                          `json:"gas_open"`
	GasOpenedWithoutAir bool                          `json:"gas_opened_without_air"`
	ExhaustRunning      bool                          `json:"exhaust_running"`
	ExhaustStoppedAt    time.Time                     `json:"exhaust_stopped_at"`
	LastShutdownAt      time.Time                     `json:"last_shutdown_at"`
	GlazeDensity        float64                       `json:"glaze_density"`
	GlazeGlazed         bool                          `json:"glaze_glazed"`
	Thickness           float64                       `json:"thickness"`
	DryerDone           bool                          `json:"dryer_done"`
	Moisture            float64                       `json:"moisture"`
	FedCount            int                           `json:"fed_count"`
	LastGap             float64                       `json:"last_gap"`
	DwellMinutes        float64                       `json:"dwell_minutes"`
	DensitySensor       float64                       `json:"density_sensor"`
	RelightAllowed      bool                          `json:"relight_allowed"`
	Zones               []string                      `json:"zones"`
	ZoneBurners         map[string]string             `json:"zone_burners"`
	ZoneAverages        map[string]float64            `json:"zone_averages"`
	ZoneSectionCounts   map[string]int                `json:"zone_section_counts"`
	BurnerAdjustments   map[string]float64            `json:"burner_adjustments"`
	SectionPositions    map[string]int                `json:"section_positions"`
	SectionZones        map[string]string             `json:"section_zones"`
	PlanSteps           []string                      `json:"plan_steps"`
	PlanResults         map[string]bool               `json:"plan_results"`
	PlanHistory         []plan.StepResult             `json:"plan_history"`
	SensorReadings      []sensor.Reading              `json:"sensor_readings"`
	SensorTrends        map[string][]sensor.Reading   `json:"sensor_trends"`
	Sections            []kiln.Section                `json:"sections"`
	EntryGap            kiln.EntryGap                 `json:"entry_gap"`
	AuditCount          int                           `json:"audit_count"`
}

func (s *Server) buildState() State {
	auditCount, _ := s.auditCtl.Count()
	zones := s.kilnReg.SortedZones()
	zoneAverages := make(map[string]float64, len(zones))
	zoneBurners := make(map[string]string, len(zones))
	zoneSectionCounts := make(map[string]int, len(zones))
	burnerAdjustments := make(map[string]float64, len(zones))
	for _, zone := range zones {
		zoneAverages[zone] = s.tempCtl.ZoneAverage(zone)
		burnerID := s.tempCtl.BurnerForZone(zone)
		zoneBurners[zone] = burnerID
		zoneSectionCounts[zone] = len(s.kilnReg.ZoneSections(zone))
		burnerAdjustments[burnerID] = s.burnerCtl.PowerFor(burnerID)
	}
	sectionPositions := make(map[string]int, len(s.kilnReg.Sections()))
	sectionZones := make(map[string]string, len(s.kilnReg.Sections()))
	for _, section := range s.kilnReg.Sections() {
		if position, ok := s.kilnReg.PositionOf(section.ID); ok {
			sectionPositions[section.ID] = position
		}
		if zone, ok := s.kilnReg.ZoneForSection(section.ID); ok {
			sectionZones[section.ID] = zone
		}
	}
	trends := make(map[string][]sensor.Reading)
	for _, reading := range s.sensors.All() {
		trends[reading.SensorID] = s.sensors.Trend(reading.SensorID)
	}
	dwell, _ := s.tempCtl.DwellFor(10)
	densitySensor := 0.0
	if reading, ok := s.sensors.Read("sensor-density"); ok {
		densitySensor = reading.Value
	}
	return State{
		ActiveCurve:         s.tempCtl.ActiveCurve(),
		Curve:               s.tempCtl.DurableCurve(),
		Alarm:               s.tempCtl.Alarm(),
		RollerRunning:       s.rollerCtl.Running(),
		RollerCurve:         s.rollerCtl.CurveInUse(),
		RollerGain:          s.rollerCtl.SpeedGain(),
		RollerSpeed:         s.rollerCtl.LineSpeed(),
		GapConfirmed:        s.rollerCtl.GapConfirmed(),
		BurnerIgnited:       s.burnerCtl.Ignited(),
		BurnerPower:         s.burnerCtl.Power(),
		BurnerLowPower:      s.burnerCtl.LowPower(),
		BurnerInterlock:     s.burnerCtl.InterlockHeld(),
		AirEstablished:      s.burnerCtl.AirEstablished(),
		GasOpen:             s.tempCtl.Gas().IsOpen(),
		GasOpenedWithoutAir: s.tempCtl.Gas().OpenedWithoutAir(),
		ExhaustRunning:      s.tempCtl.Exhaust().Running(),
		ExhaustStoppedAt:    s.tempCtl.Exhaust().StoppedAt(),
		LastShutdownAt:      s.burnerCtl.ClosedAt(),
		GlazeDensity:        s.glazeCtl.Density(),
		GlazeGlazed:         s.glazeCtl.Glazed(),
		Thickness:           s.dryerCtl.Thickness(),
		DryerDone:           s.dryerCtl.IsDone(),
		Moisture:            s.dryerCtl.Moisture(),
		FedCount:            s.convCtl.FedCount(),
		LastGap:             s.convCtl.LastGap(),
		DwellMinutes:        dwell,
		DensitySensor:       densitySensor,
		RelightAllowed:      s.tempCtl.RelightAllowed(),
		Zones:               zones,
		ZoneBurners:         zoneBurners,
		ZoneAverages:        zoneAverages,
		ZoneSectionCounts:   zoneSectionCounts,
		BurnerAdjustments:   burnerAdjustments,
		SectionPositions:    sectionPositions,
		SectionZones:        sectionZones,
		PlanSteps:           s.planReg.Steps(),
		PlanResults:         s.planReg.Results(),
		PlanHistory:         s.executor.History(),
		SensorReadings:      s.sensors.All(),
		SensorTrends:        trends,
		Sections:            s.kilnReg.Sections(),
		EntryGap:            s.kilnReg.EntryGap(),
		AuditCount:          auditCount,
	}
}
