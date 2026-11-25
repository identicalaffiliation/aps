package domain

type Simulator struct {
	currentTime float64
	calendar    *EventCalendar
	sd          *SelectionDispatcher
	pd          *PlacementDispatcher
}

func NewSimulator(
	calendar *EventCalendar,
	pd *PlacementDispatcher,
	sd *SelectionDispatcher,
) *Simulator {
	return &Simulator{
		calendar: calendar,
		pd:       pd,
		sd:       sd,
	}
}

func (s *Simulator) Step() bool {
	event, ok := s.calendar.Next()
	if !ok {
		return false
	}

	s.currentTime = event.At

	switch event.Status {
	case Generation:
		request := &Request{
			SourceID:    event.SourceID,
			GeneratedAt: s.currentTime,
		}
		s.pd.Place(request, s.currentTime)

	case ServiceEnd:
		for _, device := range s.sd.Devices {
			if device.ID == event.DeviceID {
				device.Finish(s.currentTime)
				break
			}
		}
	}

	const serviceDuration = 2.70
	for {
		device, endAt := s.sd.DispatchOne(s.currentTime, serviceDuration)
		if device == nil {
			break
		}

		s.calendar.Schedule(Event{
			At:       endAt,
			Status:   ServiceEnd,
			DeviceID: device.ID,
		})
	}

	return true
}
