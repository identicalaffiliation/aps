package domain

import (
	"fmt"
	"math/rand"
	"slices"
)

type Simulator struct {
	currentTime     float64
	calendar        *EventCalendar
	sd              *SelectionDispatcher
	pd              *PlacementDispatcher
	sources         []Source
	arrivalRNG      *rand.Rand
	serviceDuration func() float64
	requestsLimit   int
	stats           statistics
	incidents       []Incident
}

func NewSimulator(calendar *EventCalendar, pd *PlacementDispatcher, sd *SelectionDispatcher) *Simulator {
	return &Simulator{
		calendar:        calendar,
		pd:              pd,
		sd:              sd,
		serviceDuration: func() float64 { return 2.70 },
		stats:           statistics{sources: make(map[int]*sourceTotals)},
	}
}

func (s *Simulator) scheduleArrival(source *Source) {
	s.calendar.Schedule(Event{
		At:       s.currentTime + source.nextInterval(s.arrivalRNG),
		Status:   Generation,
		SourceID: source.ID,
	})
}

func (s *Simulator) Step() bool {
	return s.step(nil)
}

func (s *Simulator) RunAuto() ResultsTable {
	for s.Step() {
	}
	return s.Results()
}

func (s *Simulator) Incidents() []Incident {
	return slices.Clone(s.incidents)
}

func (s *Simulator) step(trace *[]string) bool {
	event, ok := s.calendar.Next()
	if !ok {
		return false
	}

	s.currentTime = event.At
	switch event.Status {
	case Generation:
		s.handleGeneration(event, trace)
	case ServiceEnd:
		for _, device := range s.sd.Devices {
			if device.ID == event.DeviceID {
				request := device.Finish(s.currentTime)
				s.stats.recordServed(request)
				s.incidents = append(s.incidents, Incident{
					RequestID: request.ID, SourceID: request.SourceID, RequestNumber: request.Number,
					DeviceID: device.ID, Type: request.Type, ObjectID: request.ObjectID,
					RegisteredAt: request.FinishedAt,
				})
				if trace != nil {
					*trace = append(*trace, fmt.Sprintf("П%d завершил %s, инцидент зарегистрирован",
						device.ID, request.Label()))
				}
				break
			}
		}
	}

	for {
		device, slot := s.sd.nextAssignment()
		if device == nil {
			break
		}

		request, endAt := s.sd.startAssignment(device, slot, s.currentTime, s.serviceDuration())
		s.calendar.Schedule(Event{At: endAt, Status: ServiceEnd, DeviceID: device.ID})
		if trace != nil {
			*trace = append(*trace, fmt.Sprintf("%s извлечена из ячейки %d и назначена на П%d до %.4f",
				request.Label(), slot+1, device.ID, endAt))
		}
	}
	return true
}

func (s *Simulator) handleGeneration(event Event, trace *[]string) {
	id := s.stats.total.generated + 1
	var request *Request
	if len(s.sources) == 0 {
		request = &Request{
			ID: id, SourceID: event.SourceID, GeneratedAt: s.currentTime,
			Number: s.stats.source(event.SourceID).generated + 1,
		}
	} else {
		source := &s.sources[event.SourceID-1]
		request = source.generate(id, s.currentTime)
		if id < s.requestsLimit {
			s.scheduleArrival(source)
		} else {
			s.calendar.cancelArrivals()
		}
	}

	s.stats.recordGenerated(request)
	slot, evicted := s.pd.Place(request, s.currentTime)
	if evicted != nil {
		s.stats.recordRejected(evicted)
	}

	if trace != nil {
		*trace = append(*trace, fmt.Sprintf("И%d сгенерировал %s", request.SourceID, request.Label()))
		if evicted != nil {
			*trace = append(*trace, fmt.Sprintf("%s вытеснена из ячейки %d", evicted.Label(), slot+1))
		}
		*trace = append(*trace, fmt.Sprintf("%s поставлена в ячейку %d", request.Label(), slot+1))
	}
}
