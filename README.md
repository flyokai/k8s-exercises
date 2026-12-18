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
| 1.4 The project, step 2 | [todo-app/manifests](todo-app/manifests) | `1.4` |
| 1.5 The project, step 3 | [todo-app](todo-app) | `1.5` |
| 1.6 The project, step 4 | [todo-app/manifests/service.yaml](todo-app/manifests/service.yaml) | `1.6` |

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

Web server; port chosen with the `PORT` env var (default `3000`, set to `3000` in
the manifest). Logs `Server started in port NNNN` on start. `GET /` returns a
small HTML page.

```sh
make todo-run                 # local: go run
make todo-deploy              # build image, k3d image import, kubectl apply -f todo-app/manifests
make todo-logs                # -> Server started in port 3000
make todo-forward             # kubectl port-forward, then open http://localhost:3000
make todo-open                # curl via NodePort: http://localhost:8083
```

### NodePort access (1.6)

`todo-app-svc` is a `NodePort` Service: port `1234` inside the cluster,
`targetPort` `3000` on the pod, `nodePort` `30080` on every node. The k3d load
balancer maps host port `8083` to `30080` (8081/8082 are used by another local
cluster), so the app is at http://localhost:8083.

`make cluster` creates new clusters with this mapping. To add it to an existing cluster:

```sh
k3d cluster edit k3s-exercise --port-add 8083:30080@loadbalancer
```

Equivalent manual steps:

```sh
docker build -f todo-app/Dockerfile -t todo-app:1.5 .
k3d image import todo-app:1.5
kubectl apply -f todo-app/manifests/
kubectl logs -f deployment/todo-app-dep
kubectl port-forward deployment/todo-app-dep 3000:3000
```
