# netlab

The cluster setup behind every **(lab)** capture in
`brain-vault/k8s/networking/net-05-k8s-services-dns.md` (chapter 5: Services,
kube-proxy, DNS). Everything lives in the scratch namespace `netlab` on the k3d
cluster `k3s-default` (3 nodes: `server-0`, `agent-0`, `agent-1`).

```bash
make up        # create and wait until ready
make help      # one target per experiment, in the order of the chapter
make down      # delete the namespace
```

Another cluster: `make up CLUSTER=k3s-exercise` (any target takes `CLUSTER=`).

## Manifests

| File | What | Chapter section |
|---|---|---|
| [namespace.yaml](manifests/namespace.yaml) | Namespace `netlab` | |
| [echo.yaml](manifests/echo.yaml) | Deployment `echo`: 3 × `traefik/whoami` on port 8080 (named `http`), 2 s readiness probe on `/health` | 5.3, 5.6, 5.7 |
| [echo-svc.yaml](manifests/echo-svc.yaml) | ClusterIP Service `echo-svc`, port `web` 80 → `targetPort: http` | 5.3–5.6, 5.8, 5.9 |
| [echo-headless.yaml](manifests/echo-headless.yaml) | Headless Service `echo-headless` | 5.8, 5.10 |
| [ext.yaml](manifests/ext.yaml) | ExternalName Service `ext` → `example.com` | 5.8, 5.10 |
| [legacy-web.yaml](manifests/legacy-web.yaml) | Selectorless Service `legacy-web` + hand-written EndpointSlice → an example.com IP | 5.8 |
| [client.yaml](manifests/client.yaml) | Pod `client` (`nicolaka/netshoot`) that every in-cluster test runs from | all |

## Experiments

| Target | Shows | Section |
|---|---|---|
| `status` | Pods (IP, node), Services, EndpointSlices | |
| `roster` | `echo-svc`'s EndpointSlice as YAML | 5.3 |
| `unready` / `ready` | Make one pod fail readiness (`POD=<name>` to choose), see `ready=false` in the roster; then undo | 5.3 |
| `rules` | `KUBE-SERVICES` and the `KUBE-SVC` probability ladder on the client's node | 5.5, 5.6 |
| `conntrack` | conntrack entries for the ClusterIP (original vs reply direction) | 5.5 |
| `timeout` / `refused` | The failure signatures: wrong port (no rule, timeout) and zero endpoints (REJECT) | 5.5 |
| `balance` / `per-connection` | 12 connections spread over pods; 4 requests on one connection stick to one pod | 5.6 |
| `affinity` | `sessionAffinity: ClientIP`: 8 connections, one pod | 5.6 |
| `nodeport` / `local` | NodePort from the laptop, then `externalTrafficPolicy: Local` (pod sees the real client IP) | 5.8, 5.9 |
| `svc-reset` | Undo `affinity` / `nodeport` / `local` | |
| `headless` | Headless A records = ready pod IPs (run during `unready` to see one drop out) | 5.8 |
| `legacy` | Hand-written roster: curl through the ClusterIP, the DNAT rule to the external IP | 5.8 |
| `dns` / `dns-trace` | `resolv.conf`, A/SRV/CNAME answers; tcpdump of `ndots:5` walking the search list | 5.10 |

`unready` uses whoami's `POST /health` (body = status code to return from then on).
The pod keeps running; only its readiness changes.

## Notes

- Pod IPs, ClusterIPs, NodePorts and node IPs change every time the namespace or
  cluster is re-created, so they won't match the note's numbers. The structure will.
- `legacy-web.yaml` hard-codes one of example.com's IPs (`104.20.23.154`, valid
  on 2026-12-23). If `make legacy` stops returning 200, replace it with a
  current one from `dig +short example.com`.
- `rules`, `conntrack` and `legacy` read iptables on the node the `client` pod
  runs on, via `docker exec` (k3d node container name = node name).
