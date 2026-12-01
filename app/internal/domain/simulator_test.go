package domain

import (
	"math"
	"reflect"
	"testing"
)

func TestSimulator_HappyFlow(t *testing.T) {
	t.Parallel()

	const (
		arrivalAt = 0.84
		finishAt  = 3.54
		tolerance = 1e-9
	)

	buf := NewBuffer(3)
	p1 := NewDevice(1)
	pd := NewPlacementDispatcher(buf)
	sd := NewSelectionDispatcher(buf, p1)
	calendar := &EventCalendar{}
	sim := NewSimulator(calendar, pd, sd)

	calendar.Schedule(Event{
		At:       arrivalAt,
		Status:   Generation,
		SourceID: 2,
	})

	if !sim.Step() {
		t.Fatal("first Step() returned false, want generation")
	}
	if sim.currentTime != arrivalAt {
		t.Fatalf("time after generation = %g, want %g", sim.currentTime, arrivalAt)
	}

	request := p1.Curr
	if request == nil {
		t.Fatal("P1 has no request after generation")
	}
	if request.SourceID != 2 || request.Status != InService {
		t.Fatalf("request source = %d, status = %v, want source 2 and status %v",
			request.SourceID, request.Status, InService)
	}
	if request.BufferedAt != arrivalAt || request.ServiceStartAt != arrivalAt {
		t.Fatalf("buffered at %g, started at %g, want both at %g",
			request.BufferedAt, request.ServiceStartAt, arrivalAt)
	}
	if slot := buf.FindOccupiedSlot(0); slot != -1 {
		t.Fatalf("buffer slot %d is occupied, want empty buffer", slot)
	}
	if pd.pointer != 1 || sd.Pointer != 1 {
		t.Fatalf("put pointer = %d, take pointer = %d, want both at 1",
			pd.pointer, sd.Pointer)
	}

	if !sim.Step() {
		t.Fatal("second step returned false, want service completion")
	}
	if math.Abs(sim.currentTime-finishAt) > tolerance {
		t.Fatalf("completion time = %g, want approximately %g", sim.currentTime, finishAt)
	}
	if request.Status != Served {
		t.Fatalf("request status = %v, want %v", request.Status, Served)
	}
	if request.FinishedAt != sim.currentTime {
		t.Fatalf("FinishedAt = %g, want %g", request.FinishedAt, sim.currentTime)
	}
	if !p1.IsFree() {
		t.Fatal("P1 is still busy after service completion")
	}

	if sim.Step() {
		t.Fatal("third Step() returned true, want empty calendar")
	}

	result := sim.Results()
	if result.Total.Generated != 1 || result.Total.Served != 1 || result.Total.AvgTimeInBuffer != 0 {
		t.Fatalf("unexpected totals after completion: %+v", result.Total)
	}
	if got := result.Devices[0].Utilization; math.Abs(got-2.70/finishAt) > tolerance {
		t.Fatalf("P1 utilization = %g, want approximately %g", got, 2.70/finishAt)
	}
}

func TestSimulator_OverflowThenService(t *testing.T) {
	t.Parallel()

	const (
		arrivalAt = 10.00
		p2EndAt   = 11.10
		p1EndAt   = 12.40
		newEndAt  = 12.90
		tolerance = 1e-9
	)

	buf := NewBuffer(3)
	oldest := &Request{SourceID: 2, Number: 5}
	second := &Request{SourceID: 1, Number: 7}
	third := &Request{SourceID: 3, Number: 4}

	oldest.MarkBuffered(7.20)
	second.MarkBuffered(8.00)
	third.MarkBuffered(9.50)

	buf.PutAt(oldest, 0)
	buf.PutAt(second, 1)
	buf.PutAt(third, 2)

	p1, p2 := NewDevice(1), NewDevice(2)
	p1.Start(&Request{SourceID: 3, Number: 3}, 9.70, 2.70)
	previous := &Request{SourceID: 2, Number: 4}
	p2.Start(previous, 8.40, 2.70)

	calendar := &EventCalendar{}
	calendar.Schedule(Event{At: p1EndAt, Status: ServiceEnd, DeviceID: p1.ID})
	calendar.Schedule(Event{At: p2EndAt, Status: ServiceEnd, DeviceID: p2.ID})
	calendar.Schedule(Event{At: arrivalAt, Status: Generation, SourceID: 1})

	pd := NewPlacementDispatcher(buf)
	sd := NewSelectionDispatcher(buf, p1, p2)
	sim := NewSimulator(calendar, pd, sd)
	sim.serviceDuration = func() float64 { return 1.80 }

	if !sim.Step() {
		t.Fatal("first Step() returned false, want generation")
	}
	if oldest.Status != Rejected || oldest.FinishedAt != arrivalAt {
		t.Fatalf("oldest request: status = %v, finished at = %g, want Rejected at %g",
			oldest.Status, oldest.FinishedAt, arrivalAt)
	}

	if len(sim.Incidents()) != 0 {
		t.Fatal("evicting an alarm registered an incident")
	}

	incoming := buf.slots[0]
	if incoming == nil || incoming == oldest {
		t.Fatal("slot 0 does not contain the incoming request")
	}
	if incoming.SourceID != 1 || incoming.Status != InBuffer || incoming.BufferedAt != arrivalAt {
		t.Fatalf("incoming request after generation = %+v", incoming)
	}
	if pd.pointer != 1 || sd.Pointer != 0 {
		t.Fatalf("put pointer = %d, take pointer = %d, want 1 and 0",
			pd.pointer, sd.Pointer)
	}

	if !sim.Step() {
		t.Fatal("second Step() returned false, want P2 service completion")
	}
	if previous.Status != Served || previous.FinishedAt != p2EndAt {
		t.Fatalf("previous P2 request: status = %v, finished at = %g, want Served at %g",
			previous.Status, previous.FinishedAt, p2EndAt)
	}
	if p2.Curr != incoming {
		t.Fatal("P2 did not take the incoming request from slot 0")
	}
	if incoming.Status != InService || incoming.ServiceStartAt != p2EndAt {
		t.Fatalf("incoming request: status = %v, started at = %g, want InService at %g",
			incoming.Status, incoming.ServiceStartAt, p2EndAt)
	}
	if buf.slots[0] != nil || buf.slots[1] != second || buf.slots[2] != third {
		t.Fatal("buffer after dispatch: want slot 0 empty and slots 1 and 2 unchanged")
	}
	if sd.Pointer != 1 {
		t.Fatalf("take pointer = %d, want 1", sd.Pointer)
	}
	if math.Abs(p2.EndAt-newEndAt) > tolerance {
		t.Fatalf("P2 end time = %g, want approximately %g", p2.EndAt, newEndAt)
	}
	incidents := sim.Incidents()
	if len(incidents) != 1 || incidents[0].RequestNumber != previous.Number ||
		incidents[0].DeviceID != p2.ID || incidents[0].RegisteredAt != p2EndAt {
		t.Fatalf("incidents = %+v, want only the previous alarm completed by P2", incidents)
	}
}

func TestSimulator_ConfiguredRun(t *testing.T) {
	t.Parallel()

	cfg := SimulationConfig{
		Sources: []SourceConfig{
			{Lambda: 8, AlarmType: "неисправность", ObjectID: "датчик-1"},
			{Lambda: 7, AlarmType: "нарушение", ObjectID: "СКУД-2"},
		},
		DeviceCount: 1, BufferCapacity: 1, ServiceMin: 1, ServiceMax: 2,
		RequestsLimit: 100, Seed: 42,
	}
	automatic, err := NewConfiguredSimulator(cfg)
	if err != nil {
		t.Fatal(err)
	}
	stepwise, err := NewConfiguredSimulator(cfg)
	if err != nil {
		t.Fatal(err)
	}

	for lastTime := 0.0; ; {
		step, ok := stepwise.StepWithSnapshot()
		if !ok {
			break
		}
		if step.Time < lastTime {
			t.Fatalf("model clock moved backwards: %g after %g", step.Time, lastTime)
		}
		lastTime = step.Time

		if step.Total.Generated == cfg.RequestsLimit {
			for _, event := range step.Calendar {
				if event.Status == Generation {
					t.Fatalf("pending arrival after reaching the limit: %+v", event)
				}
			}
		}
	}

	got := stepwise.Results()
	if want := automatic.RunAuto(); !reflect.DeepEqual(got, want) {
		t.Fatalf("stepwise results differ from automatic run: got %+v, want %+v", got, want)
	}
	if got.Total.Generated != cfg.RequestsLimit || got.Total.Rejected == 0 || got.Total.Served == 0 {
		t.Fatalf("unexpected totals: %+v", got.Total)
	}
	for _, source := range append(got.Sources, got.Total) {
		if source.Generated != source.Served+source.Rejected {
			t.Errorf("request counts do not balance: %+v", source)
		}
	}
	incidents := stepwise.Incidents()
	if len(incidents) != got.Total.Served {
		t.Fatalf("registered %d incidents, want %d served alarms", len(incidents), got.Total.Served)
	}
	for _, incident := range incidents {
		source := cfg.Sources[incident.SourceID-1]
		if incident.Type != source.AlarmType || incident.ObjectID != source.ObjectID {
			t.Errorf("incident metadata does not match its simulated source: %+v", incident)
		}
	}
	if stepwise.sd.Buf.FindOccupiedSlot(0) != -1 || !stepwise.sd.Devices[0].IsFree() {
		t.Fatal("run ended before the buffer and device were drained")
	}
}
