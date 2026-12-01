package domain

import "sort"

type SourceStats struct {
	SourceID          int
	Generated         int
	Rejected          int
	Served            int
	RejectProbability float64
	AvgTimeInSystem   float64
	AvgTimeInBuffer   float64
	AvgServiceTime    float64
	VarTimeInBuffer   float64
	VarServiceTime    float64
}

type DeviceStats struct {
	DeviceID    int
	Utilization float64
}

type ResultsTable struct {
	Time    float64
	Total   SourceStats
	Sources []SourceStats
	Devices []DeviceStats
}

type moments struct {
	count int
	mean  float64
	sumSq float64
}

func (m *moments) add(value float64) {
	m.count++
	delta := value - m.mean
	m.mean += delta / float64(m.count)
	m.sumSq += delta * (value - m.mean)
}

func (m moments) variance() float64 {
	if m.count == 0 {
		return 0
	}
	return max(0, m.sumSq/float64(m.count))
}

type sourceTotals struct {
	generated int
	rejected  int
	wait      moments
	service   moments
	inSystem  moments
}

func (st *sourceTotals) recordServed(request *Request) {
	st.wait.add(request.ServiceStartAt - request.BufferedAt)
	st.service.add(request.FinishedAt - request.ServiceStartAt)
	st.inSystem.add(request.FinishedAt - request.GeneratedAt)
}

func (st *sourceTotals) results(sourceID int) SourceStats {
	row := SourceStats{
		SourceID: sourceID, Generated: st.generated, Rejected: st.rejected,
		Served: st.service.count, AvgTimeInSystem: st.inSystem.mean,
		AvgTimeInBuffer: st.wait.mean, AvgServiceTime: st.service.mean,
		VarTimeInBuffer: st.wait.variance(), VarServiceTime: st.service.variance(),
	}
	if st.generated > 0 {
		row.RejectProbability = float64(st.rejected) / float64(st.generated)
	}
	return row
}

type statistics struct {
	total   sourceTotals
	sources map[int]*sourceTotals
}

func (st *statistics) source(id int) *sourceTotals {
	if st.sources[id] == nil {
		st.sources[id] = &sourceTotals{}
	}
	return st.sources[id]
}

func (st *statistics) recordGenerated(request *Request) {
	st.total.generated++
	st.source(request.SourceID).generated++
}

func (st *statistics) recordRejected(request *Request) {
	st.total.rejected++
	st.source(request.SourceID).rejected++
}

func (st *statistics) recordServed(request *Request) {
	st.total.recordServed(request)
	st.source(request.SourceID).recordServed(request)
}

func (s *Simulator) Results() ResultsTable {
	results := ResultsTable{Time: s.currentTime, Total: s.stats.total.results(0)}
	for id, totals := range s.stats.sources {
		results.Sources = append(results.Sources, totals.results(id))
	}
	sort.Slice(results.Sources, func(i, j int) bool {
		return results.Sources[i].SourceID < results.Sources[j].SourceID
	})
	for _, device := range s.sd.Devices {
		utilization := 0.0
		if s.currentTime > 0 {
			busy := device.busyTime
			if device.Curr != nil {
				busy += s.currentTime - device.Curr.ServiceStartAt
			}
			utilization = busy / s.currentTime
		}
		results.Devices = append(results.Devices, DeviceStats{DeviceID: device.ID, Utilization: utilization})
	}
	return results
}
