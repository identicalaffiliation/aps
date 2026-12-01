package domain

import (
	"slices"
	"sort"
)

type EventCalendar struct {
	events []Event
}

func NewEventCalendar() *EventCalendar {
	return &EventCalendar{events: make([]Event, 0)}
}

func (ec *EventCalendar) Schedule(e Event) {
	ec.events = append(ec.events, e)
}

func (ec *EventCalendar) Next() (Event, bool) {
	if len(ec.events) == 0 {
		return Event{}, false
	}

	nextIndex := 0
	for i := 1; i < len(ec.events); i++ {
		candidate := ec.events[i]
		next := ec.events[nextIndex]
		if eventBefore(candidate, next) {
			nextIndex = i
		}
	}

	event := ec.events[nextIndex]
	ec.events = append(ec.events[:nextIndex], ec.events[nextIndex+1:]...)
	return event, true
}

func eventBefore(a, b Event) bool {
	return a.At < b.At || (a.At == b.At && a.Status == ServiceEnd && b.Status == Generation)
}

func (ec *EventCalendar) cancelArrivals() {
	ec.events = slices.DeleteFunc(ec.events, func(event Event) bool {
		return event.Status == Generation
	})
}

func (ec *EventCalendar) snapshot() []Event {
	events := slices.Clone(ec.events)
	sort.SliceStable(events, func(i, j int) bool { return eventBefore(events[i], events[j]) })
	return events
}
