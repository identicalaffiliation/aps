package domain

type DeviceState struct {
	ID      int
	Request string
	EndAt   float64
}

type StepSnapshot struct {
	Time        float64
	Actions     []string
	Calendar    []Event
	Buffer      []string
	PutPointer  int
	TakePointer int
	Devices     []DeviceState
	Sources     []SourceStats
	Total       SourceStats
}

func (s *Simulator) StepWithSnapshot() (StepSnapshot, bool) {
	var actions []string
	if !s.step(&actions) {
		return StepSnapshot{}, false
	}
	return s.snapshot(actions), true
}

func (s *Simulator) Snapshot() StepSnapshot {
	return s.snapshot(nil)
}

func (s *Simulator) snapshot(actions []string) StepSnapshot {
	slots := make([]string, len(s.pd.buf.slots))
	for i, request := range s.pd.buf.slots {
		if request != nil {
			slots[i] = request.Label()
		}
	}

	devices := make([]DeviceState, len(s.sd.Devices))
	for i, device := range s.sd.Devices {
		devices[i].ID = device.ID
		if device.Curr != nil {
			devices[i].Request = device.Curr.Label()
			devices[i].EndAt = device.EndAt
		}
	}

	results := s.Results()
	return StepSnapshot{
		Time: s.currentTime, Actions: actions, Calendar: s.calendar.snapshot(),
		Buffer: slots, PutPointer: s.pd.pointer + 1, TakePointer: s.sd.Pointer + 1,
		Devices: devices, Sources: results.Sources, Total: results.Total,
	}
}
