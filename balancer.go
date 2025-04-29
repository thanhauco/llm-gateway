package main

import "sync/atomic"

type Balancer struct {
	providers []Provider
	idx       uint64
}

func NewBalancer(providers []Provider) *Balancer {
	return &Balancer{providers: providers}
}

func (b *Balancer) Next() Provider {
	i := atomic.AddUint64(&b.idx, 1)
	return b.providers[int(i)%len(b.providers)]
}
