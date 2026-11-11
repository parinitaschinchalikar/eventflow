# eventflow

An event ingestion service written in Go and deployed on Kubernetes.

> Status: in progress. Currently learning Go and designing the API.

## What it does (planned)

- Receives events (logs, errors, orders) over a REST API
- Puts them in a Redis queue so the API stays fast
- A worker saves them to Postgres
- Runs as multiple copies on Kubernetes with health checks and auto-scaling
- Exposes Prometheus metrics for monitoring

## Tech stack

- Go
- PostgreSQL
- Redis
- Docker
- Kubernetes (kind for local development)
- GitHub Actions (CI)

## Roadmap

- [ ] Basic API with in-memory storage
- [ ] Postgres storage
- [ ] Redis queue and worker
- [ ] Logs, health checks and metrics
- [ ] Docker and docker-compose
- [ ] Kubernetes manifests (Kustomize)
- [ ] CI pipeline
- [ ] Load test results and architecture diagram

## Why this project

I'm building this to learn backend engineering with Go and Kubernetes.
A separate project will add an AI agent that watches this service and
diagnoses failures in real time.