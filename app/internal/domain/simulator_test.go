package domain

import (
	"math"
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
}

func TestSimulator_OverflowThenService(t *testing.T) {
	t.Parallel()

	const (
		arrivalAt = 10.00
		p2EndAt   = 11.10
		p1EndAt   = 12.40
		newEndAt  = 13.80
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

	if !sim.Step() {
		t.Fatal("first Step() returned false, want generation")
	}
	if oldest.Status != Rejected || oldest.FinishedAt != arrivalAt {
		t.Fatalf("oldest request: status = %v, finished at = %g, want Rejected at %g",
			oldest.Status, oldest.FinishedAt, arrivalAt)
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
}
