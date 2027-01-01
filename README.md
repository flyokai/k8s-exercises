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
| 1.11 Persisting data | [log-output](log-output), [ping-pong](ping-pong) | `1.11` |
| 1.12 The project, step 6 | [todo-app](todo-app), [volumes](volumes) | `1.12` |
| 1.13 The project, step 7 | [todo-app](todo-app) | `1.13` |
| 2.1 Connecting pods | [log-output](log-output), [ping-pong](ping-pong) | `2.1` |
| 2.2 The project, step 8 | [todo-backend](todo-backend), [todo-app](todo-app) | `2.2` |
| 2.3 Keep them separated | [namespaces](namespaces), [log-output](log-output), [ping-pong](ping-pong) | `2.3` |
| 2.4 The project, step 9 | [namespaces](namespaces), [todo-app](todo-app), [todo-backend](todo-backend), [volumes](volumes) | `2.4` |
| 2.5 Documentation and ConfigMaps | [log-output](log-output) | `2.5` |
| 2.6 The project, step 10 | [todo-app](todo-app), [todo-backend](todo-backend) | `2.6` |
| 2.7 Stateful applications | [ping-pong](ping-pong) | `2.7` |
| 2.8 The project, step 11 | [todo-backend](todo-backend) | `2.8` |
| 2.9 The project, step 12 | [todo-reminder](todo-reminder) | `2.9` |
| 2.10 The project, step 13 | [todo-backend](todo-backend), [monitoring](monitoring) | `2.10` |
| 3.1 Pingpong GKE | [ping-pong/gke](ping-pong/gke) | `3.1` |
| 3.2 Back to Ingress | [log-output/gke](log-output/gke), [ping-pong/gke](ping-pong/gke) | `3.2` |
| 3.3 To the Gateway | [gateway](gateway), [log-output/gke](log-output/gke), [ping-pong/gke](ping-pong/gke) | `3.3` |
| 3.4 Rewritten routing | [ping-pong](ping-pong), [ping-pong/gke](ping-pong/gke) | `3.4` |
| 3.5 The project, step 14 | [project](project), [todo-app](todo-app), [todo-backend](todo-backend), [todo-reminder](todo-reminder) | `3.5` |
| 3.6 The project, step 15 | [.github/workflows/project.yaml](.github/workflows/project.yaml) | `3.6` |
| 3.7 The project, step 16 | [.github/workflows/project.yaml](.github/workflows/project.yaml) | `3.7` |
| 3.8 The project, step 17 | [.github/workflows/project-delete.yaml](.github/workflows/project-delete.yaml) | `3.8` |

## Namespaces (2.3, 2.4)

| Namespace | Contents |
|---|---|
| `exercises` | log-output, ping-pong (2.3) |
| `project` | todo-app, todo-backend, `todo-app-claim` (2.4), todo-reminder (2.9) |

They are defined in [namespaces/](namespaces), and every manifest sets its
namespace in the metadata. The deploy targets create them first (`make namespaces`).
`todo-app-pv` has no namespace, because PersistentVolumes belong to the whole cluster.

Apps that call each other share a namespace, so the short Service names
(`ping-pong-svc`, `todo-backend-svc`) still work. From another namespace the host
would be, for example, `ping-pong-svc.exercises`. The Ingress URLs are unchanged.

```sh
kubectl get all,ingress -n exercises
kubectl get all,ingress,pvc -n project
```

A namespace can't be changed on an existing object, so moving means creating the
objects again and deleting the old ones:

```sh
# 2.3
kubectl delete -n default deployment/log-output-dep service/log-output-svc ingress/log-output-ingress \
  deployment/ping-pong-dep service/ping-pong-svc ingress/ping-pong-ingress
# 2.4, before deploying to the new namespace
kubectl delete -n default deployment/todo-app-dep service/todo-app-svc ingress/todo-app-ingress \
  deployment/todo-backend-dep service/todo-backend-svc pvc/todo-app-claim
kubectl delete pv/todo-app-pv
```

The PV has to be recreated because it stays reserved for the old claim in
`default`. Its files stay on the node, so the cached picture survives the move.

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
make log-run                  # local: writer + reader sharing a temp file, http://localhost:3000 (needs ping-run)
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

### Ping-pong count over HTTP (2.1)

`GET /` shows the latest log line and ping-pong's request count:

```
$ curl http://localhost:8084/
2026-12-19T10:16:30.198Z: 490e41ec-007d-4f4a-a916-23108446b79a
Ping / Pongs: 4
```

On every request the reader calls `GET /pings` on ping-pong at `PINGPONG_URL`
(`http://ping-pong-svc:2346/pings`). The Service name is resolved by the cluster
DNS. If ping-pong doesn't answer within 3 seconds, the reader returns `502`.

In 1.11 the two apps shared the count through a file on a persistent volume.
That volume is gone: the pods can run on different nodes, and the writer and
reader share an `emptyDir` again. To remove the old claim and volume from an
existing cluster:

```sh
kubectl delete pvc/log-output-claim pv/log-output-pv
```

### ConfigMap (2.5)

`log-output-config` ([log-output/manifests/configmap.yaml](log-output/manifests/configmap.yaml))
gives the reader a file and an env variable, which it prints before the usual output:

```
$ curl http://localhost:8084/
file content: this text is from file
env variable: MESSAGE=hello world
2026-12-29T07:10:30.198Z: 490e41ec-007d-4f4a-a916-23108446b79a
Ping / Pongs: 4
```

- `information.txt` is mounted as a volume in `/etc/log-output` and read on every
  request (`INFO_PATH`), so an edit shows up within a minute or two of applying it.
- `MESSAGE` is an env variable, so a new value needs `make log-restart`.

## The project with Kustomize (3.5)

Each app's `manifests/` has a `kustomization.yaml`, and [project/](project) combines them
into one deployment per cluster:

| | [project/k3d](project/k3d/kustomization.yaml) | [project/gke](project/gke/kustomization.yaml) |
|---|---|---|
| Images | `k3d image import` | Artifact Registry |
| Entry point | `todo-app-ingress` | `project-gateway`, with its own IP |
| Image cache | `local` PV from [volumes/](volumes) | persistent disk |
| Database volume | `local-path` | persistent disk |

```sh
make project-deploy           # k3d: everything at once; todo-deploy etc. still deploy one app
kubectl kustomize project/gke # print the manifests without applying them
```

On GKE, after `make gke-setup` and `make gke-cluster` (see
[below](#google-kubernetes-engine-3135)):

```sh
make gke-project-deploy       # push the images, create the db Secret, apply project/gke
make gke-project-open         # print the URL and check it
make gke-project-delete       # delete the namespace, with its load balancer and disks
```

- todo-app runs as a non-root user, so `fsGroup` makes the new disk writable for it. Its
  strategy is `Recreate`, because the disk can only be attached to one node at a time.
- The route publishes only `/`, `/image` and `/todos`, so `POST /shutdown` can't be
  reached from the internet. The page has no login: anyone with the IP can add todos.

### Automatic deployment (3.6)

[.github/workflows/project.yaml](.github/workflows/project.yaml) runs on every push
that changes the project. It builds the three images, pushes them tagged
`<branch>-<commit>`, sets those tags in `project/gke` with `kustomize edit set image`, applies
the result and waits for the rollout.

```sh
make gke-github-setup         # once: allow this repository's workflows to push and deploy
make gke-cluster              # the workflow needs the cluster, and fails without it
```

- No key or GitHub secret is stored: GitHub signs a token for each run, and Google Cloud
  exchanges it for a short-lived one, only for this repository.
- Its service account can push to the `k8s-exercises` registry and change objects in the
  clusters, but not create or delete clusters.
- The readiness probe of todo-app makes the rollout, and so the workflow, fail if the
  new version doesn't answer.

### An environment for each branch (3.7, 3.8)

`main` is deployed to the namespace `project`, and every other branch to a namespace named
after it, with its own database, disks, Gateway and IP. So the branch name has to be a valid
namespace name: `new-page`, not `feature/new_page`.

```sh
git switch -c new-page        # change something in the project, commit, then
git push -u origin new-page   # creates the environment
kubectl get gateway -n new-page               # its IP
kubectl get namespaces -L project-branch      # all environments
git push origin --delete new-page             # deletes the environment
```

- A branch that doesn't change the project gets no environment, unless the workflow is
  started by hand for it.
- The workflow labels the namespaces it creates with `project-branch`, and refuses to
  deploy a branch to an existing namespace without it, such as `exercises`.
- [project-delete.yaml](.github/workflows/project-delete.yaml) deletes the namespace with
  that label when the branch is deleted, and with it the data, the disks and the load
  balancer. The images stay in the registry.
- Each environment costs money for its load balancer and two disks. Delete the branches
  before `make gke-cluster-delete`, or those are left behind.

## todo-app

Web server; port chosen with the `PORT` env var (set to `3000` in
the manifest). Logs `Server started in port NNNN` on start. `GET /` returns
the project page ([todo-app/index.html](todo-app/index.html), embedded in the binary).

```sh
make todo-run                 # local: go run, image cached in .files/image.jpg (needs backend-run)
make todo-deploy              # build image, k3d image import, kubectl apply -k todo-app/manifests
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
  `make todo-deploy` runs `make volumes` first, which creates that directory,
  world-writable because the app runs as distroless `nonroot` (uid 65532), and
  applies the PV and claim. `make volumes-delete` removes them; the files stay.
- The file's modification time is when it was fetched, so its age survives
  restarts. Within `IMAGE_TTL` (`10m`) every request gets the same image.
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
`IMAGE_TTL=30s make todo-run` locally, or edit it in
`todo-app-config` and run `make todo-restart`.

### Todo input (1.13)

Below the picture, the page now has:

- a todo input limited to 140 characters (`maxlength`, plus a "characters left"
  counter);
- a **Send** button, disabled while the input is blank;
- the list of todos (hardcoded in 1.13, from todo-backend since 2.2).

The page is an `html/template` ([todo-app/index.html](todo-app/index.html))
rendered with the todos and the length limit.

### Todos from todo-backend (2.2)

The page is still rendered on the server; the browser only talks to todo-app:

- `GET /` fetches the list from todo-backend at `TODO_BACKEND_URL`
  (`http://todo-backend-svc:2345/todos`) and renders it. If the backend is down,
  the page shows a notice instead of the list.
- **Send** submits the form to `POST /todos` on todo-app, which creates the todo
  in todo-backend and redirects to `/`. An invalid todo gets `400`, and an
  unreachable backend `502`.

### Configuration (2.6)

Neither the project's code nor its Dockerfiles contain ports, URLs or other settings.
Everything comes from env variables; if one is missing, the app logs its name and exits.

| Variable | Used by | Defined in |
|---|---|---|
| `PORT` | both | the deployments, next to `containerPort` |
| `MAX_TODO_LENGTH` | both | `todo-app-config` and `todo-backend-config`, keep them equal |
| `IMAGE_PATH`, `IMAGE_URL`, `IMAGE_TTL` | todo-app | `todo-app-config` |
| `TODO_BACKEND_URL` | todo-app | `todo-app-config` |
| `PGHOST`, `PGPORT`, `PGUSER`, `PGDATABASE` | todo-backend and its Postgres | `todo-backend-config` |
| `PGPASSWORD` | todo-backend and its Postgres | Secret `todo-backend-db`, not in git |

The ConfigMaps are in each app's `manifests/configmap.yaml` and loaded with
`envFrom`. Env variables are read at startup, so after changing a ConfigMap run
`make todo-restart` or `make backend-restart`. For local runs the Makefile sets them.

Equivalent manual steps:

```sh
docker build -f todo-app/Dockerfile -t todo-app:2.6 .
docker build -f todo-backend/Dockerfile -t todo-backend:2.10 .
docker build -f todo-reminder/Dockerfile -t todo-reminder:2.9 .
k3d image import todo-app:2.6 todo-backend:2.10 todo-reminder:2.9 -c k3s-exercise
docker exec k3d-k3s-exercise-agent-0 sh -c 'mkdir -p /tmp/kube/todo-app && chmod 0777 /tmp/kube/todo-app'
kubectl apply -f namespaces/
kubectl create secret generic todo-backend-db -n project --from-literal=PGPASSWORD=$(openssl rand -hex 24)
kubectl apply -k project/k3d/
kubectl logs -n project -f deployment/todo-app-dep
kubectl port-forward -n project deployment/todo-app-dep 3000:3000
```

## todo-backend

Stores the project's todos in Postgres.
Its configuration is described in [Configuration (2.6)](#configuration-26).

| Endpoint | Request | Response |
|---|---|---|
| `GET /todos` | | `200` `[{"id":1,"content":"Learn Go"}]` |
| `POST /todos` | `{"content":"Learn Go"}` | `201` with the todo; `400` if it is blank or longer than 140 characters |

`todo-backend-svc` is a `ClusterIP` Service (port `2345` → pod `3000`) with no
Ingress, so only pods in the cluster can reach it.

```sh
make backend-run              # local: port 3002 (todo-run uses it), needs db-run
make backend-deploy           # build image, k3d image import, create the db Secret, apply todo-backend/manifests
make backend-logs
```

### Todos in Postgres (2.8)

The setup is the same as for [ping-pong](#counter-in-postgres-27): a StatefulSet
`todo-backend-db` with one replica
([todo-backend/manifests/postgres.yaml](todo-backend/manifests/postgres.yaml)), a
headless Service, and a volume from `volumeClaimTemplates`. The settings are in
`todo-backend-config` and the password in the Secret `todo-backend-db`, which
`make backend-deploy` creates the first time.

The todos survive restarts of both pods and `make backend-delete`.

### Request logging (2.10)

todo-backend logs JSON lines: one per request, and one per todo sent to it.

```json
{"time":"...","level":"INFO","msg":"todo created","id":7,"content":"Learn Go"}
{"time":"...","level":"WARN","msg":"todo rejected","reason":"todo is longer than 140 characters","length":141,"content":"aaa..."}
{"time":"...","level":"INFO","msg":"request","method":"POST","path":"/todos","status":400,"duration_ms":0}
```

The browser enforces the 140 characters too, so use curl to send a longer todo.
todo-app passes it on, and the backend rejects it with `400`:

```sh
curl -i -d "content=$(printf 'a%.0s' {1..141})" http://todo.localhost:8084/todos
```

## Monitoring

Prometheus (metrics), Loki (logs), Alloy (sends the pod logs to Loki) and Grafana run
in the namespace `monitoring` (2.10). They are Helm charts with pinned versions,
configured by the values files in [monitoring/](monitoring).

```sh
make monitoring-deploy        # install or upgrade the four charts
make monitoring-status
make grafana-forward          # http://localhost:3030, login admin / admin
```

`make` builds Helm into the git-ignored `bin/` on first use; add `HELM=helm` to use
an installed one. Lines logged before Alloy started may be missing from Loki.
In Grafana, open Explore, select Loki, switch to Code and try:

```
{namespace="project", container="todo-backend"} | json
{namespace="project", container="todo-backend"} | json | msg="todo rejected"
```

## todo-reminder

A CronJob ([todo-reminder/manifests/cronjob.yaml](todo-reminder/manifests/cronjob.yaml))
that adds a todo `Read <URL>` with a random Wikipedia article every hour (2.9).

The program runs once and exits. It asks `RANDOM_ARTICLE_URL`
(`https://en.wikipedia.org/wiki/Special:Random`) for an article, takes the URL from
the `Location` header of the redirect, and posts the todo to `TODO_BACKEND_URL`. If
todo-backend rejects the todo because the URL is too long, it tries another article,
up to 5 in total. On any other error it exits with a failure and the Job retries it.

```sh
make reminder-deploy          # build image, k3d image import, apply todo-reminder/manifests
make reminder-now             # run it once now
make reminder-logs
```

## ping-pong

`GET /` returns `pong N`, where `N` counts the requests answered so
far, starting at `0`. In the cluster it is published under `/pingpong`, and the path is
rewritten to `/` on the way, so the app doesn't know about it (3.4). The port comes from the `PORT` env var (default `3000`).

`GET /pings` returns the number of pongs so far as plain text, without
increasing it. log-output calls it through the Service (2.1). Since 3.4 the
rewrite also makes it reachable from outside, as `/pingpong/pings`.

The count is kept in Postgres since 2.7, so it survives restarts.

```sh
make db-run                   # local Postgres in Docker, needed by ping-run
make ping-run                 # local: port 3001 (log-run reads the count from it)
make ping-deploy              # build image, k3d image import, create the db Secret, apply ping-pong/manifests
make ping-open                # curl via the ingress: http://localhost:8084/pingpong
```

```
$ curl http://localhost:8084/pingpong
pong 0
$ curl http://localhost:8084/pingpong
pong 1
```

### Counter in Postgres (2.7)

`ping-pong-db` ([ping-pong/manifests/postgres.yaml](ping-pong/manifests/postgres.yaml))
is a StatefulSet with one Postgres replica. Its data is on a `local-path` volume from
`volumeClaimTemplates`, and the headless Service `ping-pong-db-svc` gives it a DNS name.

- Host, port, user and database are in the ConfigMap `ping-pong-db-config`, which
  both the app and Postgres use.
- The password is only in the Secret `ping-pong-db`, not in git. `make ping-deploy`
  creates it with a random value the first time (`make ping-secret`). Postgres reads it
  only when it initialises an empty volume, so delete the Secret and the claim
  `data-ping-pong-db-0` together or not at all.
- On startup the app retries until the database answers, then creates its table.

`make ping-delete` keeps the volume and the Secret, so the count is still there after
the next deploy. Without `make`, create the Secret before applying the manifests:

```sh
kubectl create secret generic ping-pong-db -n exercises --from-literal=PGPASSWORD=$(openssl rand -hex 24)
```

### Ingress (1.9)

`ping-pong-svc` is a `ClusterIP` Service (port `2346` → pod `3000`).
`ping-pong-ingress` ([ping-pong/manifests/ingress.yaml](ping-pong/manifests/ingress.yaml))
routes `/pingpong` to it, while `log-output-ingress` owns `/` on the same default
host. Traefik merges the rules of both Ingresses and picks the longest matching
prefix. The Middleware `ping-pong-strip-prefix` in the same file removes `/pingpong` from
the path before the request reaches the app (3.4).

## Google Kubernetes Engine (3.1–3.5)

This section covers log-output and ping-pong; the project is [above](#the-project-with-kustomize-35).

[ping-pong/gke](ping-pong/gke/kustomization.yaml) and
[log-output/gke](log-output/gke/kustomization.yaml) are kustomize overlays on the
`manifests/` of each app. They change only what differs from k3d:

| | k3d | GKE |
|---|---|---|
| Images | `k3d image import` | pulled from Artifact Registry |
| Routing | one Ingress per app, merged by Traefik | one Gateway, and an HTTPRoute per app |
| `/pingpong` → `/` | Traefik Middleware | `URLRewrite` filter in the HTTPRoute |
| Database volume | `local-path` | persistent disk from the default storage class |

- The Gateway ([gateway/gateway.yaml](gateway/gateway.yaml)) is the load balancer with its
  IP. Each app attaches its own `route.yaml` to it: `/` goes to log-output and
  `/pingpong` to ping-pong, because the longest matching prefix wins (3.3).
- The load balancer sends traffic to a Service only if its health check answers 200. By
  default it asks for `/`, which would increase ping-pong's count since 3.4, so
  [ping-pong/gke/healthcheck.yaml](ping-pong/gke/healthcheck.yaml) points it to `/healthz`.
- log-output's `/` asks ping-pong for the count, so it is unhealthy while ping-pong is down.
- Earlier releases exposed the apps with a `LoadBalancer` Service (`3.1`) and with one
  Ingress for both apps and `NodePort` Services (`3.2`).

```sh
make gke-setup            # once: APIs, image registry, push and pull access
make gke-cluster          # create the cluster
make gke-ping-deploy      # push the image, deploy ping-pong and Postgres
make gke-log-deploy       # push the images, deploy log-output and the Gateway, wait for its IP
make gke-open             # curl http://<gateway IP>/ and /pingpong
```

After the Gateway gets its IP, it takes some more minutes until the load balancer
answers; until then expect 404, 502 or no connection.

A cluster created before 3.3 needs the Gateway API turned on, and its old Ingress, which
is a second load balancer, deleted:

```sh
make gke-gateway-api
kubectl delete -n exercises ingress/log-output-ingress
```

It costs money while it runs. Delete the namespaces first, so that the load balancers
and the disks go too:

```sh
make gke-ping-delete gke-project-delete gke-cluster-delete
make gke-leftovers        # should list nothing
```

If something is still listed after the cluster is gone, delete it by its `NAME`.
Deleting a disk also deletes the data on it:

```sh
make gke-disk-delete DISK=<name>   # a disk, usually pvc-<uuid>
make gke-lb-delete LB=<name>       # a load balancer's forwarding rule
make gke-lb-delete LB=<name> LB_SCOPE=--global   # if its REGION is empty (from a Gateway)
```
