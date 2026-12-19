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
| 1.7 External access with Ingress | [log-output](log-output) | `1.7` |
| 1.8 The project, step 5 | [todo-app/manifests/ingress.yaml](todo-app/manifests/ingress.yaml) | `1.8` |
| 1.9 More services | [ping-pong](ping-pong) | `1.9` |
| 1.10 Even more services | [log-output](log-output) | `1.10` |
| 1.11 Persisting data | [volumes](volumes), [log-output](log-output), [ping-pong](ping-pong) | `1.11` |
| 1.12 The project, step 6 | [todo-app](todo-app), [volumes](volumes) | `1.12` |
| 1.13 The project, step 7 | [todo-app](todo-app) | `1.13` |

## log-output

Since 1.10 log-output is one pod with two containers, built from
[log-output/writer](log-output/writer) and [log-output/reader](log-output/reader).
The writer generates a random UUID on startup and prints it with a timestamp
every 5 seconds:

```
2026-12-18T10:48:38.694Z: bfc6291f-734b-4c06-aa23-b28af2ba0888
```

```sh
make cluster                  # k3d cluster with 2 agents (if missing)
make log-run                  # local: writer + reader sharing a temp file, http://localhost:3000
make log-deploy               # build both images, k3d image import, kubectl apply -f log-output/manifests
make log-restart              # rollout restart
make log-logs                 # follow logs of both containers
make log-open                 # curl via the ingress: http://localhost:8084
```

### Ingress access (1.7)

`GET /` returns the current status, which is the latest timestamp and the
random string. Since 1.10 the reader container serves it (`PORT`, default `3000`):

```
$ curl http://localhost:8084/
2026-12-19T04:37:02.713Z: 88ea64c3-ab1e-4d5e-9a75-9e932b13c93c
```

`log-output-svc` (ClusterIP, port `2345` → pod `3000`) is exposed by
`log-output-ingress`, which uses k3s's built-in Traefik controller. The k3d load
balancer maps host port `8084` to port `80` (Traefik). `make cluster` creates new
clusters with this mapping. To add it to an existing cluster:

```sh
k3d cluster edit k3s-exercise --port-add 8084:80@loadbalancer
```

### Two containers, one pod (1.10)

- **writer** writes each line to `FILE_PATH` (`/usr/src/app/files/log.txt`). It
  writes a temp file and renames it over the old one, so the file always holds
  the latest complete line.
- **reader** returns that file at `GET /` on port `3000`, or `503` until the
  first line is written. It mounts the volume read-only.
- The two share an `emptyDir` volume mounted at `/usr/src/app/files`. The
  volume lives as long as the pod, so a restart generates a new random string.

The Service, Ingress and URL are unchanged: http://localhost:8084/.

### Shared persistent volume (1.11)

log-output and ping-pong share one PersistentVolume. `GET /` shows the latest
log line and ping-pong's request count:

```
$ curl http://localhost:8084/
2026-12-19T10:16:30.198Z: 490e41ec-007d-4f4a-a916-23108446b79a
Ping / Pongs: 4
```

- [volumes/](volumes) holds the cluster-admin side, kept apart from the apps:
  - `log-output-pv` is a `local` PV at `/tmp/kube/log-output` on node
    `k3d-k3s-exercise-agent-0`, with storage class `manual` and reclaim policy `Retain`.
  - `log-output-claim` binds to it by `volumeName`.
- `log-output-dep` mounts the claim instead of the 1.10 `emptyDir`. Both of its
  containers and `ping-pong-dep` mount it at `/usr/src/app/files`.
- The PV is `ReadWriteOnce` and pinned to agent-0 by `nodeAffinity`, so the
  scheduler puts both pods on that node. ReadWriteOnce limits the volume to one
  node, not to one pod.
- The reader shows `Ping / Pongs: 0` until ping-pong has written its file.

```sh
make volumes                  # mkdir + chmod 0777 the directory on agent-0, kubectl apply -f volumes/
make volumes-delete           # remove PVC + PV; the files stay on the node
```

`make log-deploy` and `make ping-deploy` run `make volumes` first. The
directory is world-writable because the apps run as distroless `nonroot`
(uid 65532) and the directory belongs to root.

## todo-app

Web server; port chosen with the `PORT` env var (default `3000`, set to `3000` in
the manifest). Logs `Server started in port NNNN` on start. `GET /` returns
the project page ([todo-app/index.html](todo-app/index.html), embedded in the binary).

```sh
make todo-run                 # local: go run, image cached in .files/image.jpg
make todo-deploy              # build image, k3d image import, kubectl apply -f todo-app/manifests
make todo-logs                # -> Server started in port 3000
make todo-forward             # kubectl port-forward, then open http://localhost:3000
make todo-open                # curl via the ingress: http://todo.localhost:8084
make todo-crash               # POST /shutdown: container exits and restarts (1.12)
```

### Ingress access (1.8)

`todo-app-svc` is now a `ClusterIP` Service: port `1234` inside the cluster,
`targetPort` `3000` on the pod. Exercise 1.6 used a `NodePort` (`30080`, host
port `8083`); the Service no longer has one.

`todo-app-ingress` routes the host `todo.localhost` to the Service, using the
same Traefik entry point as log-output (host port `8084`). log-output keeps `/`
on the default host, so the project is at http://todo.localhost:8084. Browsers
and curl resolve `*.localhost` to 127.0.0.1, so you don't need to edit `/etc/hosts`.

To remove the old NodePort mapping from an existing cluster:

```sh
k3d cluster edit k3s-exercise --port-delete 8083:30080@loadbalancer
```

### Cached picture (1.12)

The page shows a random 1200×1200 picture from [Lorem Picsum](https://picsum.photos/1200),
served by the app at `GET /image`:

- The image is cached at `IMAGE_PATH` (`/usr/src/app/files/image.jpg`) on
  `todo-app-claim`. The claim is bound to `todo-app-pv`, a `local` PV at
  `/tmp/kube/todo-app` on agent-0, defined in [volumes/](volumes).
- The file's modification time is when it was fetched, so its age survives
  restarts. Within `IMAGE_TTL` (default `10m`) every request gets the same image.
- Once the image is older than that, it is served one more time while a new one
  downloads in the background, and the next request gets the new image. If the
  download fails, the old image stays.
- If there is no image yet, the first request waits for the download.
- Responses carry `Last-Modified` and `Cache-Control: no-cache`, so browsers
  revalidate (`304`) and see the new image as soon as it exists.
- `POST /shutdown` stops the server to simulate a crash: `make todo-crash`.
  Kubernetes restarts the container, which serves the cached image without
  downloading it again.

To try the refresh quickly, set `IMAGE_TTL` to something short, for example
`IMAGE_TTL=30s make todo-run` locally, or edit it in the deployment.

### Todo input (1.13)

Below the picture, the page now has:

- a todo input limited to 140 characters (`maxlength`, plus a "characters left"
  counter);
- a **Send** button, disabled while the input is blank. It does not send anything
  yet: the form's submit is cancelled in the browser;
- a list of hardcoded todos (`todos` in [todo-app/main.go](todo-app/main.go)).

The page is an `html/template` ([todo-app/index.html](todo-app/index.html))
rendered with the todos and the length limit.

Equivalent manual steps:

```sh
docker build -f todo-app/Dockerfile -t todo-app:1.13 .
k3d image import todo-app:1.13
docker exec k3d-k3s-exercise-agent-0 sh -c 'mkdir -p /tmp/kube/todo-app && chmod 0777 /tmp/kube/todo-app'
kubectl apply -f volumes/
kubectl apply -f todo-app/manifests/
kubectl logs -f deployment/todo-app-dep
kubectl port-forward deployment/todo-app-dep 3000:3000
```

## ping-pong

`GET /pingpong` returns `pong N`, where `N` counts the requests answered so
far, starting at `0`. The port comes from the `PORT` env var (default `3000`).

Since 1.11 the total request count is written to `COUNTER_PATH`
(`/usr/src/app/files/pingpong.txt`, on the shared volume) after every request
and read back on startup, so the count survives pod restarts. log-output reads
the same file.

```sh
make ping-run                 # local: port 3001, counter in .files/pingpong.txt (log-run reads it)
make ping-deploy              # build image, k3d image import, apply ping-pong/manifests (deployment, service, ingress)
make ping-open                # curl via the ingress: http://localhost:8084/pingpong
```

```
$ curl http://localhost:8084/pingpong
pong 0
$ curl http://localhost:8084/pingpong
pong 1
```

### Ingress (1.9)

`ping-pong-svc` is a `ClusterIP` Service (port `2346` → pod `3000`).
`ping-pong-ingress` ([ping-pong/manifests/ingress.yaml](ping-pong/manifests/ingress.yaml))
routes `/pingpong` to it, while `log-output-ingress` owns `/` on the same default
host. Traefik merges the rules of both Ingresses and picks the longest matching
prefix. It forwards the path unchanged, so the app serves `/pingpong` itself.

