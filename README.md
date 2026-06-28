# gitops-microservice-demo

A small, production-shaped microservice that demonstrates a full cloud-native
DevOps workflow end to end: **containerization → CI/CD → Kubernetes/Helm →
observability**. The Go app is deliberately tiny (zero third-party
dependencies); the point is the operational tooling around it.

[![ci](https://github.com/venkateswarisudalai/gitops-microservice-demo/actions/workflows/ci.yml/badge.svg)](https://github.com/venkateswarisudalai/gitops-microservice-demo/actions/workflows/ci.yml)

## What this shows

| Area | Implementation |
| --- | --- |
| **Containerization** | Multi-stage [`Dockerfile`](./Dockerfile) → static binary on a non-root **distroless** base (~10 MB, no shell) |
| **CI/CD** | [GitHub Actions](./.github/workflows/ci.yml): `go vet` + `golangci-lint` + race tests → Helm lint → image build → **Trivy** scan → push to GHCR |
| **Kubernetes + Helm** | [Helm chart](./deploy/helm/app) with Deployment, Service, **HPA**, Ingress and Prometheus **ServiceMonitor** |
| **Observability** | Native Prometheus `/metrics`, plus `/healthz` (liveness) and `/readyz` (readiness) probes |
| **Production hygiene** | Graceful **SIGTERM** draining, structured JSON logging, `restricted`-PSS security context |

## The service

| Endpoint | Purpose |
| --- | --- |
| `GET /` | JSON with service name, version, commit, pod hostname |
| `GET /healthz` | Liveness probe |
| `GET /readyz` | Readiness probe |
| `GET /metrics` | Prometheus exposition (request counter, in-flight gauge, build info) |

## Run it locally

```bash
make run                 # http://localhost:8080
curl localhost:8080/
curl localhost:8080/metrics

make test                # race-enabled unit tests + coverage
make docker-build        # build the container image
make helm-lint           # lint + render the Helm chart
```

## Deploy to Kubernetes

```bash
# Spin up a throwaway local cluster
kind create cluster --config deploy/kind-cluster.yaml

make docker-build
kind load docker-image ghcr.io/venkateswarisudalai/gitops-microservice-demo:<tag>

helm install demo deploy/helm/app \
  --set image.tag=<tag> \
  --set autoscaling.enabled=false   # local clusters usually lack metrics-server

kubectl port-forward svc/demo-gitops-microservice-demo 8080:80
```

Against a real cluster, just push a tag — CI builds and publishes the image to
GHCR, and your CD tool (Argo CD / Flux) syncs the Helm release. Tune the
`image.tag` and `ingress` / `serviceMonitor` toggles in
[`values.yaml`](./deploy/helm/app/values.yaml) per environment.

## CI/CD pipeline

```
push / PR
   │
   ├─ test ─────  go vet · golangci-lint · go test -race
   ├─ helm ─────  helm lint · helm template
   │
   └─ image ────  (needs: test, helm)
                  docker buildx → Trivy CRITICAL/HIGH scan → push to GHCR
                  (SARIF results upload to the Security tab)
```

Images are not pushed on pull requests — only on `main` and `v*` tags.

## Project layout

```
.
├── main.go / main_test.go          # the service + tests
├── Dockerfile                      # multi-stage, distroless, non-root
├── Makefile                        # make help to list targets
├── .golangci.yml                   # lint config
├── .github/workflows/ci.yml        # CI/CD pipeline
└── deploy/
    ├── kind-cluster.yaml           # local test cluster
    └── helm/app/                   # Helm chart (Deployment, Service, HPA, Ingress, ServiceMonitor)
```

## Possible next steps

- Add a Terraform / OpenTofu module to provision the cluster and a GHCR pull secret.
- Wire Argo CD so a tag push auto-syncs the Helm release (true GitOps).
- Ship a Grafana dashboard JSON alongside the ServiceMonitor.

## License

[MIT](./LICENSE)
