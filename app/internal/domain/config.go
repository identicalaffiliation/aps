package domain

import (
	"fmt"
	"math"
	"math/rand"
)

type SimulationConfig struct {
	Sources        []SourceConfig
	DeviceCount    int
	BufferCapacity int
	ServiceMin     float64
	ServiceMax     float64
	RequestsLimit  int
	Seed           int64
}

func NewConfiguredSimulator(cfg SimulationConfig) (*Simulator, error) {
	if len(cfg.Sources) == 0 || cfg.DeviceCount < 1 || cfg.BufferCapacity < 1 || cfg.RequestsLimit < 1 {
		return nil, fmt.Errorf("нужны хотя бы один источник, один прибор, одно место в буфере и одна заявка")
	}
	if !finite(cfg.ServiceMin) || !finite(cfg.ServiceMax) ||
		cfg.ServiceMin < 0 || cfg.ServiceMax <= 0 || cfg.ServiceMax < cfg.ServiceMin {
		return nil, fmt.Errorf("границы обслуживания должны удовлетворять 0 ≤ a ≤ b и b > 0")
	}
	for i, source := range cfg.Sources {
		if !finite(source.Lambda) || source.Lambda <= 0 || !finite(1/source.Lambda) {
			return nil, fmt.Errorf("интенсивность источника И%d должна быть конечной и положительной", i+1)
		}
	}

	buffer := NewBuffer(cfg.BufferCapacity)
	devices := make([]*Device, cfg.DeviceCount)
	for i := range devices {
		devices[i] = NewDevice(i + 1)
	}
	s := NewSimulator(NewEventCalendar(), NewPlacementDispatcher(buffer), NewSelectionDispatcher(buffer, devices...))
	s.requestsLimit = cfg.RequestsLimit
	s.sources = make([]Source, len(cfg.Sources))
	s.arrivalRNG = rand.New(rand.NewSource(cfg.Seed))
	serviceRNG := rand.New(rand.NewSource(s.arrivalRNG.Int63()))
	s.serviceDuration = func() float64 {
		return cfg.ServiceMin + (cfg.ServiceMax-cfg.ServiceMin)*serviceRNG.Float64()
	}

	for i, source := range cfg.Sources {
		s.sources[i] = Source{ID: i + 1, SourceConfig: source}
		s.stats.sources[i+1] = &sourceTotals{}
		s.scheduleArrival(&s.sources[i])
	}
	return s, nil
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
