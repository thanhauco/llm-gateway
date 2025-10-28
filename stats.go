package main

import "sync/atomic"

type Stats struct {
	totalReqs uint64
	totalErrs uint64
}

func (s *Stats) IncrReq() {
	atomic.AddUint64(&s.totalReqs, 1)
}

func (s *Stats) IncrErr() {
	atomic.AddUint64(&s.totalErrs, 1)
}

func (s *Stats) Get() (uint64, uint64) {
	return atomic.LoadUint64(&s.totalReqs), atomic.LoadUint64(&s.totalErrs)
}
