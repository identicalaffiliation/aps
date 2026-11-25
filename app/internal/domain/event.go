package domain

const (
	Generation EventStatus = iota
	ServiceEnd
)

type EventStatus int

type Event struct {
	At       float64
	Status   EventStatus
	SourceID int
	DeviceID int
}
