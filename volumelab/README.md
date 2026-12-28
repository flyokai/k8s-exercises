# volumelab

The experiments behind the **(real)** captures in
`brain-vault/k8s/volumes-deep-dive.md`: volumes, PVs, PVCs, StorageClasses, CSI.

They were first run as throwaway scripts on a temporary cluster. This is a
cleaned-up, re-runnable version of them, plus a pod test of the note's seeding
example.

```bash
make up        # k3d cluster `vol-lab`: 1 server, 2 agents (~15 s)
make help      # one target per experiment
make down      # delete the cluster
```

It uses its own cluster and its own kubeconfig (`.kubeconfig`, git-ignored), so
your other clusters and `~/.kube/config` aren't touched. To run `kubectl` by hand:

```bash
export KUBECONFIG=$PWD/.kubeconfig
kubectl -n volumelab get pods,pvc
```

Every experiment deletes its own leftovers first, so it can be run again. They
don't depend on each other, except where the table says so.

## Experiments

| Target | Shows | Manifests | Section |
|---|---|---|---|
| `anatomy` | Five volume types as directories on the node and as mounts in the container; the PV that `local-path` writes | [01-anatomy](manifests/01-anatomy.yaml) | 1, 3 |
| `subpath` | A ConfigMap update reaches a normal mount but not a `subPath` one. **After `anatomy`** | same | 11 |
| `hidden` | An empty volume over `/bin`: `executable file not found` | [02-hidden](manifests/02-hidden.yaml) | 1 |
| `seed` | An init container copies the image's files into the volume, only once | [02-seed](manifests/02-seed.yaml) | 1 |
| `binding` | Five claims, three static PVs: the smallest fit wins, and why the rest stay `Pending` | [PVs](manifests/03-binding-pvs.yaml), [claims](manifests/03-binding-claims.yaml) | 4 |
| `affinity` | Volume on one node, pod forced to another | [04-affinity](manifests/04-affinity.yaml) | 5 |
| `nodename` | `nodeName` skips the scheduler, so the PVC is never provisioned | [04-nodename](manifests/04-nodename.yaml) | 3 |
| `recover` | `FailedMount` on a missing directory; then a `Released` PV bound to a re-created claim, data intact | [PV](manifests/05-recover-pv.yaml), [claim](manifests/05-recover-claim.yaml), [pod](manifests/05-recover-pod.yaml) | 1, 6 |
| `protection` | A PVC deleted while in use: `Terminating`, refuses new pods, then PV and data go | [07-protection](manifests/07-protection.yaml), [late pod](manifests/07-protection-late.yaml) | 6 |
| `access-modes` | RWO admits a second pod on the node, RWOP doesn't, `local-path` refuses RWX | [first pods](manifests/06-access-modes.yaml), [second pods](manifests/06-access-modes-second.yaml) | 7 |
| `rollout` | Old and new pod writing at once with `RollingUpdate`, not with `Recreate` | [08-rollout](manifests/08-rollout.yaml) | 8 |
| `statefulset` | `db-1` gets its volume back after scaling; claims outlive the StatefulSet | [09-statefulset](manifests/09-statefulset.yaml) | 9 |
| `sts-order` | Pods start 0, 1, 2 and update 2, 1, 0; a deleted pod is replaced only once it's gone; DNS per pod (~1 min) | [09-sts-ordered](manifests/09-sts-ordered.yaml) | 9 |
| `sts-stuck` | After a bad image, `rollout undo` isn't enough: the stuck pod must be deleted | [09-sts-stuck](manifests/09-sts-stuck.yaml) | 9 |
| `sts-orphan` | `--cascade=orphan`: a re-created StatefulSet adopts running pods; a new template size doesn't resize old claims | [09-sts-orphan](manifests/09-sts-orphan.yaml) | 9 |
| `sts-postgres` | A row survives pod deletion; reinstalling with a new password keeps the old one | [09-sts-postgres](manifests/09-sts-postgres.yaml) | 9 |
| `permissions` | UID 65532 writing to five volume types, without and with `fsGroup` | [volumes](manifests/10-permissions-volumes.yaml), [without](manifests/10-permissions-nofsgroup.yaml), [with](manifests/10-permissions-fsgroup.yaml) | 10 |
| `capacity` | 50MB in a 10Mi claim; `emptyDir` limits: evicted, OOMKilled, `No space left` (~1 min) | [11-capacity](manifests/11-capacity.yaml) | 14 |
| `cfg-mounts` | One ConfigMap and one Secret mounted five ways: all keys, chosen keys, modes, `projected`, `optional`; the mount is read-only | [15-config-mounts](manifests/15-config-mounts.yaml) | 11 |
| `cfg-update` | An update reaches the directory mount only; a container restart brings it to `subPath` and env vars too | [16-config-update](manifests/16-config-update.yaml) | 11 |
| `cfg-delay` | How long an update takes when nothing wakes the kubelet (1-3 min) | same | 11 |
| `cfg-missing` | Missing object, key and `subPath`: the message for each, and what recovers by itself | [17-config-missing](manifests/17-config-missing.yaml) | 11 |
| `cfg-secret` | A `0400` Secret read by UID 65532, without and with `fsGroup` | [18-config-secret](manifests/18-config-secret.yaml) | 11 |
| `cfg-watch` | The note's Go `watchConfig` through two updates; a watch on the file dies after the first | [19-config-watch](manifests/19-config-watch.yaml), [configwatch/](configwatch) | 11 |
| `cfg-kustomize` | A hash in the ConfigMap's name turns a config change into a rollout that can be undone | [20-config-kustomize/](manifests/20-config-kustomize) | 11 |
| `cfg-limits` | `immutable` refuses edits; the 1 MiB and 256 KiB limits | | 11 |
| `move` | A volume handed to a new claim in another namespace | [old](manifests/12-move-old.yaml), [new](manifests/12-move-new.yaml) | 16 |
| `csi-up` | Installs the CSI demo driver and the snapshot controller (~1 min) | [13-csi-classes](manifests/13-csi-classes.yaml) | 12 |
| `csi` | Snapshot, overwrite, restore, clone. **After `csi-up`** | [source](manifests/13-csi-source.yaml), [snapshot](manifests/13-csi-snapshot.yaml), [copies](manifests/13-csi-copies.yaml) | 12 |
| `expand` | Growing a volume in use; shrinking is refused. **After `csi`**; the node step can take 1-2 min | | 12 |
| `immediate-trap` | A Job whose two volumes ended up on different nodes. **After `csi-up`** | [source](manifests/14-immediate-src.yaml), [Job](manifests/14-immediate-copy.yaml) | 5, 16 |
| `atomicwrite` | The note's Go `writeAtomic`, with tests (no cluster needed) | [atomicwrite/](atomicwrite) | 15 |

## Notes

- Some experiments are meant to fail: `Pending`, `FailedMount` and `OOMKilled`
  are the result. The refused shrink in `expand`, the refused edit in `sts-orphan`,
  the failed login in `sts-postgres`, the write in `cfg-mounts` and the refusals in
  `cfg-limits` print `Error ... (ignored)`.
- `csi-up` downloads two official `kubernetes-csi` repositories into `.cache/`
  (git-ignored) and runs the driver's own `deploy.sh`. Both are pinned to the
  commits used for the note.
- The demo driver runs on one node only and can't make raw block volumes inside
  k3d, so `volumeMode: Block` isn't covered. Neither is node failure.
- Static PVs are pinned to `k3d-vol-lab-agent-0`. If you rename the cluster,
  change that name in the manifests too.
- UIDs, IPs, times and node choices differ on every run.
