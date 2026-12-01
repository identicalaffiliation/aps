package domain

import "math/rand"

type SourceConfig struct {
	Lambda    float64
	AlarmType string
	ObjectID  string
}

type Source struct {
	ID int
	SourceConfig
	generated int
}

func (s *Source) generate(id int, now float64) *Request {
	s.generated++
	return &Request{
		ID:          id,
		SourceID:    s.ID,
		Number:      s.generated,
		Type:        s.AlarmType,
		ObjectID:    s.ObjectID,
		GeneratedAt: now,
	}
}

func (s *Source) nextInterval(rng *rand.Rand) float64 {
	return rng.ExpFloat64() / s.Lambda
}
