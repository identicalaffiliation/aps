package domain

import "testing"

func TestEventCalendar_Next(t *testing.T) {
	t.Parallel()

	var calendar EventCalendar

	laterArrival := Event{At: 5.0, Status: Generation, SourceID: 1}
	completion := Event{At: 5.0, Status: ServiceEnd, DeviceID: 2}
	earlierArrival := Event{At: 2.0, Status: Generation, SourceID: 3}

	calendar.Schedule(laterArrival)
	calendar.Schedule(completion)
	calendar.Schedule(earlierArrival)

	wantOrder := []Event{earlierArrival, completion, laterArrival}
	for i, want := range wantOrder {
		got, ok := calendar.Next()
		if !ok {
			t.Fatalf("next call %d: calendar is empty, want %+v", i+1, want)
		}
		if got != want {
			t.Fatalf("next call %d: got %+v, want %+v", i+1, got, want)
		}
	}

	if got, ok := calendar.Next(); ok {
		t.Fatalf("next after draining the calendar returned %+v, want ok=false", got)
	}
}
