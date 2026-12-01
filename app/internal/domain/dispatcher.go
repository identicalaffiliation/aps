package domain

import "sort"

type PlacementDispatcher struct {
	buf     *Buffer
	pointer int // put pointer
}

func NewPlacementDispatcher(b *Buffer) *PlacementDispatcher {
	return &PlacementDispatcher{buf: b, pointer: 0}
}

func (pd *PlacementDispatcher) Place(r *Request, t float64) (int, *Request) {
	freeAt := pd.buf.FindFreeSlot(pd.pointer)
	var evicted *Request
	if freeAt == -1 {
		freeAt = pd.buf.FindOldestSlot()
		evicted = pd.buf.RemoveAt(freeAt)
		evicted.Reject(t)
	}

	r.MarkBuffered(t)
	pd.buf.PutAt(r, freeAt)
	pd.pointer = (freeAt + 1) % len(pd.buf.slots)
	return freeAt, evicted
}

type SelectionDispatcher struct {
	Devices []*Device
	Buf     *Buffer
	Pointer int // take pointer
}

func NewSelectionDispatcher(buf *Buffer, devices ...*Device) *SelectionDispatcher {
	d := append(make([]*Device, 0, len(devices)), devices...)
	sort.Slice(d, func(i, j int) bool {
		return d[i].ID < d[j].ID
	})

	return &SelectionDispatcher{Devices: d, Pointer: 0, Buf: buf}
}

func (sd *SelectionDispatcher) DispatchOne(now, duration float64) (*Device, float64) {
	device, slot := sd.nextAssignment()
	if device == nil {
		return nil, 0
	}
	_, endAt := sd.startAssignment(device, slot, now, duration)
	return device, endAt
}

func (sd *SelectionDispatcher) nextAssignment() (*Device, int) {
	for _, device := range sd.Devices {
		if device.IsFree() {
			slot := sd.Buf.FindOccupiedSlot(sd.Pointer)
			if slot == -1 {
				break
			}
			return device, slot
		}
	}
	return nil, -1
}

func (sd *SelectionDispatcher) startAssignment(device *Device, slot int, now, duration float64) (*Request, float64) {
	request := sd.Buf.RemoveAt(slot)
	sd.Pointer = (slot + 1) % len(sd.Buf.slots)
	return request, device.Start(request, now, duration)
}
