# LLM Gateway

Production-grade API gateway for LLM providers.

## Features
- Multi-provider (OpenAI, Gemini, Claude)
- Load balancing
- Redis caching
- Rate limiting
- Streaming (SSE)
- Retry with backoff
- Prometheus metrics

## Usage
```bash
go run .
curl localhost:8080/health
```
