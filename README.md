# DevOps with Kubernetes 2026 — exercises (Go)

Single Go module at the repo root; each app lives in its own directory.

## Exercises

| Exercise | App | Release |
|---|---|---|
| 1.1 Getting started | [log-output](log-output) | `1.1` |

## log-output

Generates a random UUID on startup and prints it with a timestamp every 5 seconds:

```
2026-12-18T10:48:38.694Z: bfc6291f-734b-4c06-aa23-b28af2ba0888
```

```sh
make log-run                  # local: go run
make cluster                  # k3d cluster with 2 agents (if missing)
make log-deploy               # build image, k3d image import, kubectl create deployment
make log-logs                 # follow logs
```

Equivalent manual steps:

```sh
docker build -f log-output/Dockerfile -t log-output:1.1 .
k3d image import log-output:1.1
kubectl create deployment log-output-dep --image=log-output:1.1
kubectl logs -f deployment/log-output-dep
```
