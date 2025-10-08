package main

type BatchRequest struct {
	Requests []Request `json:"requests"`
}

type BatchResponse struct {
	Responses []Response `json:"responses"`
}

func ProcessBatch(reqs BatchRequest, lb *Balancer) BatchResponse {
	var resp BatchResponse
	for _, req := range reqs.Requests {
		r, _ := lb.Next().Send(req)
		resp.Responses = append(resp.Responses, *r)
	}
	return resp
}
