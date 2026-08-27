package sensor

type Calibration struct {
	Offset float64
	Gain   float64
}

func (r *Registry) Calibrate(sensorID string, calibration Calibration) {
	r.mu.Lock()
	r.calib[sensorID] = calibration
	r.mu.Unlock()
}

func (r *Registry) Calibration(sensorID string) Calibration {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.calib[sensorID]
}

func (r *Registry) AdjustedValue(sensorID string) (float64, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	reading, ok := r.readings[sensorID]
	if !ok {
		return 0, false
	}
	calibration := r.calib[sensorID]
	return reading.Value*calibration.Gain + calibration.Offset, true
}
