package sensor

import (
	"sort"
	"sync"
	"time"
)

const HistoryLimit = 12

type Reading struct {
	SensorID string
	Zone     string
	Value    float64
	At       time.Time
}

type Registry struct {
	mu       sync.Mutex
	readings map[string]Reading
	history  map[string][]Reading
	calib    map[string]Calibration
}

func NewRegistry() *Registry {
	return &Registry{
		readings: make(map[string]Reading),
		history:  make(map[string][]Reading),
		calib:    make(map[string]Calibration),
	}
}

func (r *Registry) Update(sensorID string, zone string, value float64) Reading {
	reading := Reading{SensorID: sensorID, Zone: zone, Value: value, At: time.Now()}
	r.mu.Lock()
	r.readings[sensorID] = reading
	history := append(r.history[sensorID], reading)
	if len(history) > HistoryLimit {
		history = history[len(history)-HistoryLimit:]
	}
	r.history[sensorID] = history
	r.mu.Unlock()
	return reading
}

func (r *Registry) Read(sensorID string) (Reading, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	reading, ok := r.readings[sensorID]
	return reading, ok
}

func (r *Registry) All() []Reading {
	r.mu.Lock()
	defer r.mu.Unlock()
	readings := make([]Reading, 0, len(r.readings))
	for _, reading := range r.readings {
		readings = append(readings, reading)
	}
	sort.Slice(readings, func(i, j int) bool { return readings[i].SensorID < readings[j].SensorID })
	return readings
}

func (r *Registry) ZoneValues(zone string) []Reading {
	r.mu.Lock()
	defer r.mu.Unlock()
	readings := make([]Reading, 0)
	for _, reading := range r.readings {
		if reading.Zone == zone {
			readings = append(readings, reading)
		}
	}
	sort.Slice(readings, func(i, j int) bool { return readings[i].SensorID < readings[j].SensorID })
	return readings
}

func (r *Registry) Trend(sensorID string) []Reading {
	r.mu.Lock()
	defer r.mu.Unlock()
	history := r.history[sensorID]
	copied := make([]Reading, len(history))
	copy(copied, history)
	return copied
}
