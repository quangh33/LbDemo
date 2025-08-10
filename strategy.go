package main

type BalancingStrategy interface {
	Init([]*Backend)
	GetNextBackend(req IncomingReq) *Backend
}

type RRBalancingStrategy struct {
	Index    int
	Backends []*Backend
}

func NewRRBalancingStrategy(backends []*Backend) *RRBalancingStrategy {
	s := RRBalancingStrategy{}
	s.Init(backends)
	return &s
}

func (s *RRBalancingStrategy) Init(backends []*Backend) {
	s.Index = 0
	s.Backends = backends
}

func (s *RRBalancingStrategy) GetNextBackend(_ IncomingReq) *Backend {
	s.Index = (s.Index + 1) % len(s.Backends)
	return s.Backends[s.Index]
}
