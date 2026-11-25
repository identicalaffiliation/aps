package domain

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
		earlier := candidate.At < next.At
		completesFirst := candidate.At == next.At && candidate.Status == ServiceEnd && next.Status == Generation
		if earlier || completesFirst {
			nextIndex = i
		}
	}

	event := ec.events[nextIndex]
	ec.events = append(ec.events[:nextIndex], ec.events[nextIndex+1:]...)
	return event, true
}
