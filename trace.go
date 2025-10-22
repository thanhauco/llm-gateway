package main

import (
	"context"
	"github.com/google/uuid"
)

type TraceContext struct {
	TraceID string
	SpanID  string
}

func NewTrace() TraceContext {
	return TraceContext{
		TraceID: uuid.New().String(),
		SpanID: uuid.New().String(),
	}
}

func WithTrace(ctx context.Context, tc TraceContext) context.Context {
	return context.WithValue(ctx, "trace", tc)
}
