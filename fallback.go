package main

type Fallback struct {
	primary   Provider
	secondary Provider
}

func NewFallback(p, s Provider) *Fallback {
	return &Fallback{p, s}
}

func (f *Fallback) Send(req Request) (*Response, error) {
	resp, err := f.primary.Send(req)
	if err != nil {
		return f.secondary.Send(req)
	}
	return resp, nil
}
