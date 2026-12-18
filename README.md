# DevOps with Kubernetes 2026 — exercises (Go)

Single Go module at the repo root; each app lives in its own directory with a
`Dockerfile` (build context = repo root) and a `manifests/` folder.

Images are built locally and loaded into k3d with `k3d image import` (no
registry), so manifests use fixed non-`latest` tags with `imagePullPolicy: IfNotPresent`.

## Exercises

| Exercise | App | Release |
|---|---|---|
| 1.1 Getting started | [log-output](log-output) | `1.1` |
| 1.2 The project, step 1 | [todo-app](todo-app) | `1.2` |
| 1.3 Declarative approach | [log-output/manifests](log-output/manifests) | `1.3` |

## log-output

Generates a random UUID on startup and prints it with a timestamp every 5 seconds:

```
2026-12-18T10:48:38.694Z: bfc6291f-734b-4c06-aa23-b28af2ba0888
```

```sh
make cluster                  # k3d cluster with 2 agents (if missing)
make log-deploy               # build image, k3d image import, kubectl apply -f log-output/manifests
make log-restart              # rollout restart
make log-logs                 # follow logs
```

## todo-app

Web server; port chosen with the `PORT` env var (default `3000`). Logs `Server started in port NNNN` on start.

```sh
make todo-run                 # local: go run
make cluster                  # k3d cluster with 2 agents (if missing)
make todo-deploy              # build image, k3d image import, kubectl create deployment, set PORT
make todo-logs                # -> Server started in port 3000
```

Equivalent manual steps:

```sh
docker build -f todo-app/Dockerfile -t todo-app:1.2 .
k3d image import todo-app:1.2
kubectl create deployment todo-app-dep --image=todo-app:1.2
kubectl set env deployment/todo-app-dep PORT=3000
kubectl logs -f deployment/todo-app-dep
```
