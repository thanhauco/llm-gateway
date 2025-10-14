package main

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"sync"
)

type Deduplicator struct {
	mu    sync.Mutex
	cache map[string]*Response
}

func NewDeduplicator() *Deduplicator {
	return &Deduplicator{cache: make(map[string]*Response)}
}

func (d *Deduplicator) Hash(req Request) string {
	data, _ := json.Marshal(req)
	hash := md5.Sum(data)
	return hex.EncodeToString(hash[:])
}

func (d *Deduplicator) Get(req Request) (*Response, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	resp, ok := d.cache[d.Hash(req)]
	return resp, ok
}
