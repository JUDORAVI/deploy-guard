# Deploy Guard

<p>
  <img alt="Go" src="https://img.shields.io/badge/Go-1.22-00ADD8?logo=go&logoColor=white">
  <img alt="Docker" src="https://img.shields.io/badge/Docker-distroless-2496ED?logo=docker&logoColor=white">
  <img alt="Terraform" src="https://img.shields.io/badge/Terraform-AWS-7B42BC?logo=terraform&logoColor=white">
  <img alt="License" src="https://img.shields.io/badge/License-MIT-green">
</p>

**A risk gate that says no before a bad deploy reaches users**

Score release risk from checks, canary flags and service criticality, then approve, review or block the deploy.

This is one of a set of small, self-contained SRE/platform applications built with
Go, HTMX, Docker, Kubernetes manifests and Terraform. The service keeps its data
in memory, exposes a JSON API, streams activity over SSE and renders a dark
dashboard — so it runs with a single `go run` and no database.

## Architecture

```
                 ┌─────────────────────────────────────────┐
   browser ─────▶│ Go net/http + html/template + HTMX      │
                 │  ├─ /                dashboard          │
                 │  ├─ /partials/items  HTMX table         │
                 │  ├─ /api/*           JSON API           │
                 │  ├─ /api/events      SSE activity       │
                 │  └─ /metrics         Prometheus         │
                 └────────────────┬────────────────────────┘
                                  │ in-memory store
                 ┌────────────────┴────────────────────────┐
                 │ Docker (distroless) · K8s · Terraform   │
                 └─────────────────────────────────────────┘
```

## Quick start

```bash
go run ./cmd/server
# open http://127.0.0.1:8080
```

Or with Docker:

```bash
docker build -t deploy-guard:dev .
docker run --rm -p 8080:8080 deploy-guard:dev

# app + Prometheus
docker compose up --build
```

## API

| Method | Path | Purpose |
|---|---|---|
| `GET` | `/api/health` | liveness / readiness |
| `GET` | `/api/items` | list records + summary |
| `POST` | `/api/items` | create a record |
| `GET` | `/api/items/{id}` | fetch one record |
| `DELETE` | `/api/items/{id}` | delete a record |
| `POST` | `/api/items/{id}/action` | run a domain action |
| `GET` | `/api/summary` | aggregate summary |
| `POST` | `/api/simulate` | mutate the latest record |
| `GET` | `/api/events` | SSE activity stream |
| `GET` | `/metrics` | Prometheus metrics |

Domain actions: `approve`, `block`, `rerun_checks`

```bash
curl -s localhost:8080/api/items | jq
curl -s -X POST localhost:8080/api/items \
  -H 'content-type: application/json' \
  -d '{"name":"my-record","owner":"platform"}' | jq
curl -s -X POST localhost:8080/api/items/deploy-guard-1/action \
  -H 'content-type: application/json' \
  -d '{"action":"approve"}' | jq
```

## Kubernetes

```bash
kubectl apply -k k8s/
kubectl -n deploy-guard port-forward svc/deploy-guard 8080:80
```

## Terraform (AWS)

- `terraform/ecs` — ECR, ECS Fargate service, ALB, CloudWatch logs.
- `terraform/eks` — EKS cluster + managed node group.

See [`terraform/README.md`](terraform/README.md).

## Observability

- `/metrics` exposes `app_items`, `app_actions_total`, `app_created_total`,
  `app_requests_total`.
- `observability/prometheus.yml` scraps the app; `alerts.yml` ships baseline
  alerts; `grafana-dashboard.json` is a starter dashboard.
- `observability/otel-collector-config.yaml` is a minimal OTLP collector config.

## Testing

```bash
go test -race ./...
go vet ./...
```

CI runs gofmt, vet, tests, a Docker build and Terraform validation on every push.

## Layout

```
cmd/server/            entrypoint + graceful shutdown
internal/app/          store, domain logic, HTTP API, embedded UI
internal/app/web/      HTMX dashboard (templates + static assets)
terraform/ecs|eks/     AWS infrastructure as code
k8s/                   namespace, deployment, service, HPA, ingress, ServiceMonitor
observability/         Prometheus, alerts, Grafana, OTel
.github/workflows/     CI
```

## Notes

- In-memory by design: restarting resets the demo data.
- No authentication is enabled; put it behind your ingress/gateway.
- MIT licensed. Demo/research software, not production advice.
