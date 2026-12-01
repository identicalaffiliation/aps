package domain

import "math"

const (
	calibrationStart = 100
	calibrationLimit = 100_000
)

// Calibrate estimates the run length from the observed rejection probability.
func Calibrate(cfg SimulationConfig) (ResultsTable, error) {
	cfg.RequestsLimit = calibrationStart
	previousP := 0.0
	for {
		sim, err := NewConfiguredSimulator(cfg)
		if err != nil {
			return ResultsTable{}, err
		}
		result := sim.RunAuto()
		p := result.Total.RejectProbability
		if cfg.RequestsLimit == calibrationLimit {
			return result, nil
		}
		next := float64(cfg.RequestsLimit * 2)
		if p > 0 {
			const confidenceFactor = 1.643
			const relativeError = 0.1
			required := math.Ceil(confidenceFactor * confidenceFactor * (1 - p) / (p * relativeError * relativeError))
			stable := previousP > 0 && math.Abs(p-previousP)/previousP < relativeError
			if required <= float64(cfg.RequestsLimit) && stable {
				return result, nil
			}
			if required > float64(cfg.RequestsLimit) {
				next = required
			}
		}
		previousP = p
		cfg.RequestsLimit = int(min(next, calibrationLimit))
	}
}
