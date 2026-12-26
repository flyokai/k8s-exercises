# volumelab: the experiments behind the (real) captures in
# brain-vault/k8s/volumes-deep-dive.md. Run `make help` for the list.
#
# Uses its own k3d cluster and its own kubeconfig (.kubeconfig here), so other
# clusters and ~/.kube/config are never touched. The cluster name is fixed: the
# manifests pin volumes to the node k3d-vol-lab-agent-0.
CLUSTER := vol-lab
NODE    := k3d-$(CLUSTER)-agent-0
NS      := volumelab
export KUBECONFIG := $(CURDIR)/.kubeconfig
K       := kubectl -n $(NS)
M       := manifests
READY   := $(K) wait --for=condition=Ready --timeout=90s
# Start each experiment from scratch, so every target can be re-run.
RESET   := $(K) delete --ignore-not-found --timeout=90s
EVENTS  := $(K) get events --sort-by=.lastTimestamp --no-headers -o custom-columns=R:.reason,O:.involvedObject.name,M:.message
# CSI demo driver and snapshot controller, pinned to the commits the note used.
CSI_REPO  := https://github.com/kubernetes-csi/csi-driver-host-path
CSI_REV   := bfacf5a315e76cbfe428bb2f1a2be8f3c97095f9
SNAP_REPO := https://github.com/kubernetes-csi/external-snapshotter
SNAP_REV  := e28f8763af9863f09b39828ce25228f4dbc43581

.PHONY: help up down status \
	anatomy subpath hidden seed binding affinity nodename recover \
	access-modes protection rollout statefulset permissions capacity move \
	csi-up csi expand immediate-trap atomicwrite

help:               ## list targets
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | sed 's/:.*## /\t/' | expand -t 20

## Setup -----------------------------------------------------------------
up:                 ## create the k3d cluster (1 server, 2 agents) and the namespaces
	k3d cluster get $(CLUSTER) >/dev/null 2>&1 || k3d cluster create $(CLUSTER) -a 2 --no-lb \
		--k3s-arg '--disable=traefik,metrics-server@server:0' \
		--kubeconfig-update-default=false --kubeconfig-switch-context=false --timeout 120s
	@umask 077; k3d kubeconfig get $(CLUSTER) > .kubeconfig
	kubectl apply -f $(M)/namespace.yaml

down:               ## delete the cluster and everything in it
	k3d cluster delete $(CLUSTER)
	rm -f .kubeconfig

status:             ## pods, claims, volumes and classes
	$(K) get pods,pvc -o wide
	kubectl get pv,sc

## Sections 1 and 11: mounts ---------------------------------------------
anatomy:            ## five volume types, seen from the node and from the container
	@$(RESET) -f $(M)/01-anatomy.yaml
	$(K) apply -f $(M)/01-anatomy.yaml
	$(READY) pod/anatomy
	@uid=$$($(K) get pod anatomy -o jsonpath='{.metadata.uid}'); n=$$($(K) get pod anatomy -o jsonpath='{.spec.nodeName}'); \
	echo "# on node $$n, pod $$uid"; \
	docker exec $$n sh -c "cd /var/lib/kubelet/pods/$$uid && find volumes volume-subpaths -maxdepth 2; ls -la volumes/kubernetes.io~configmap/cfg"
	@echo "# in the container"
	$(K) exec anatomy -- grep -E ' /(scratch|ram|cfg|sec|data|sub)' /proc/self/mountinfo
	kubectl get pv $$($(K) get pvc anatomy-data -o jsonpath='{.spec.volumeName}') -o yaml
	$(EVENTS) | grep anatomy

subpath:            ## update a ConfigMap: normal mount follows, subPath doesn't (after `anatomy`)
	$(K) patch configmap anatomy-cfg -p '{"data":{"app.conf":"v2"}}'
	@for i in $$(seq 60); do [ "$$($(K) exec anatomy -- cat /cfg/app.conf)" = v2 ] && break; sleep 2; done
	@echo "normal:  $$($(K) exec anatomy -- cat /cfg/app.conf)"; echo "subPath: $$($(K) exec anatomy -- cat /sub/app.conf)"

hidden:             ## an empty volume over /bin: "executable file not found"
	@$(RESET) -f $(M)/02-hidden.yaml
	$(K) apply -f $(M)/02-hidden.yaml
	$(K) wait --for=jsonpath='{.status.phase}'=Failed pod/hidden --timeout=60s
	$(K) get pod hidden -o jsonpath='{.status.containerStatuses[0].state.terminated.message}{"\n"}'

seed:               ## init container copies the image's files into the volume, once
	@$(RESET) -f $(M)/02-seed.yaml
	$(K) apply -f $(M)/02-seed.yaml
	$(READY) pod/seed
	$(K) exec seed -- ls -la /usr/share/nginx/html
	@echo "# change a file, replace the pod: the change must survive"
	$(K) exec seed -- sh -c 'echo changed > /usr/share/nginx/html/index.html'
	$(K) delete pod seed
	$(K) apply -f $(M)/02-seed.yaml
	$(READY) pod/seed
	$(K) exec seed -- cat /usr/share/nginx/html/index.html

## Sections 3-6: binding, topology, recovery -----------------------------
binding:            ## five claims against three static PVs: one binds, four explain why not
	@$(RESET) -f $(M)/03-binding-claims.yaml -f $(M)/03-binding-pvs.yaml
	$(K) apply -f $(M)/03-binding-pvs.yaml
	kubectl wait --for=jsonpath='{.status.phase}'=Available pv/volumelab-small pv/volumelab-mid pv/volumelab-big --timeout=30s
	$(K) apply -f $(M)/03-binding-claims.yaml
	$(K) wait --for=jsonpath='{.status.phase}'=Bound pvc/want2 --timeout=30s
	@sleep 3
	$(K) get pvc want2 toobig mismatch noclass typo
	$(EVENTS) | grep -E ' (toobig|mismatch|noclass|typo) '

affinity:           ## volume on agent-0, pod on agent-1: FailedScheduling
	@$(RESET) -f $(M)/04-affinity.yaml
	$(K) apply -f $(M)/04-affinity.yaml
	@sleep 4
	$(EVENTS) | grep wrong-node

nodename:           ## nodeName skips the scheduler: PVC never provisioned
	@$(RESET) -f $(M)/04-nodename.yaml
	$(K) apply -f $(M)/04-nodename.yaml
	@sleep 15
	$(K) get pod/nodename pvc/nodename
	$(EVENTS) | grep nodename

recover:            ## missing directory, then a Released PV handed back to its claim
	@$(RESET) -f $(M)/05-recover-pod.yaml -f $(M)/05-recover-claim.yaml -f $(M)/05-recover-pv.yaml
	@docker exec $(NODE) rm -rf /tmp/volumelab/recover
	$(K) apply -f $(M)/05-recover-pv.yaml -f $(M)/05-recover-claim.yaml -f $(M)/05-recover-pod.yaml
	@sleep 6
	$(EVENTS) | grep -E 'FailedMount +recover'
	docker exec $(NODE) mkdir -p /tmp/volumelab/recover
	$(READY) pod/recover
	@echo "# delete the claim (policy Retain) and create it again"
	$(K) delete -f $(M)/05-recover-pod.yaml -f $(M)/05-recover-claim.yaml
	kubectl get pv volumelab-recover
	$(K) apply -f $(M)/05-recover-claim.yaml
	@sleep 4
	$(EVENTS) | grep 'already bound to a different claim'
	@echo "# forget the old claim's identity, keep the reservation"
	kubectl patch pv volumelab-recover --type json -p '[{"op":"remove","path":"/spec/claimRef/uid"},{"op":"remove","path":"/spec/claimRef/resourceVersion"}]'
	$(K) wait --for=jsonpath='{.status.phase}'=Bound pvc/recover --timeout=60s
	$(K) apply -f $(M)/05-recover-pod.yaml
	$(READY) pod/recover
	$(K) exec recover -- cat /data/log

protection:         ## delete a PVC in use: Terminating until the pod goes, then the data is gone
	@$(RESET) -f $(M)/07-protection-late.yaml -f $(M)/07-protection.yaml
	$(K) apply -f $(M)/07-protection.yaml
	$(READY) pod/protected
	$(K) delete pvc protected --wait=false
	$(K) get pvc protected
	$(K) describe pvc protected | grep 'Used By'
	$(K) apply -f $(M)/07-protection-late.yaml
	@sleep 3
	$(EVENTS) | grep too-late
	pv=$$($(K) get pvc protected -o jsonpath='{.spec.volumeName}'); \
	$(K) delete pod protected too-late; \
	kubectl wait --for=delete pv/$$pv --timeout=60s && echo "PV $$pv is gone"

## Sections 7-9: sharing, rollouts, StatefulSets --------------------------
access-modes:       ## RWO lets a second pod in, RWOP doesn't, local-path refuses RWX
	@$(RESET) -f $(M)/06-access-modes-second.yaml -f $(M)/06-access-modes.yaml
	$(K) apply -f $(M)/06-access-modes.yaml
	$(READY) pod/rwo-1 pod/rwop-1
	$(K) apply -f $(M)/06-access-modes-second.yaml
	$(READY) pod/rwo-2
	@sleep 2
	$(K) get pod rwo-1 rwo-2 rwop-1 rwop-2 rwx-1 -o wide
	$(EVENTS) | grep -E 'FailedScheduling +rwop-2|ProvisioningFailed +rwx'

rollout:            ## RollingUpdate overlaps two writers, Recreate doesn't
	@$(RESET) -f $(M)/08-rollout.yaml
	$(K) apply -f $(M)/08-rollout.yaml
	$(K) rollout status deploy/rolling --timeout=90s
	$(K) rollout status deploy/recreate --timeout=90s
	@sleep 3
	$(K) set env deploy/rolling deploy/recreate V=v2
	$(K) rollout status deploy/rolling --timeout=60s
	$(K) rollout status deploy/recreate --timeout=60s
	@sleep 6
	@echo "# RollingUpdate"; $(K) exec deploy/rolling -- tail -n 18 /data/rolling.log
	@echo "# Recreate";      $(K) exec deploy/recreate -- tail -n 12 /data/recreate.log

statefulset:        ## scale down and up: db-1 gets its old volume back
	@$(RESET) -f $(M)/09-statefulset.yaml
	@$(RESET) pvc data-db-0 data-db-1
	$(K) apply -f $(M)/09-statefulset.yaml
	$(K) rollout status sts/db --timeout=90s
	$(K) scale sts db --replicas=1
	$(K) wait --for=delete pod/db-1 --timeout=60s
	$(K) get pvc data-db-0 data-db-1
	$(K) scale sts db --replicas=2
	$(K) rollout status sts/db --timeout=90s
	$(K) exec db-1 -- cat /data/log
	@echo "# deleting the StatefulSet keeps the claims"
	$(K) delete sts db
	$(K) get pvc data-db-0 data-db-1

## Sections 10 and 14: permissions, capacity ------------------------------
PERM_TEST := id; ls -ldn /v/*; for d in /v/*; do touch $$d/f 2>/dev/null && echo "$$d ok" || echo "$$d DENIED"; done
permissions:        ## uid 65532 on five volume types, without and with fsGroup
	@$(RESET) -f $(M)/10-permissions-nofsgroup.yaml -f $(M)/10-permissions-fsgroup.yaml -f $(M)/10-permissions-volumes.yaml
	docker exec $(NODE) sh -c 'cd /tmp && rm -rf volumelab/perm volumelab/hostpath volumelab/hostpath-new && mkdir -p volumelab/perm volumelab/hostpath'
	$(K) apply -f $(M)/10-permissions-volumes.yaml -f $(M)/10-permissions-nofsgroup.yaml
	$(READY) pod/perm-nofsgroup
	@echo "# without fsGroup"; $(K) exec perm-nofsgroup -- sh -c '$(PERM_TEST)'
	$(K) delete pod perm-nofsgroup
	$(K) apply -f $(M)/10-permissions-fsgroup.yaml
	$(READY) pod/perm-fsgroup
	@echo "# with fsGroup: 65532"; $(K) exec perm-fsgroup -- sh -c '$(PERM_TEST)'

capacity:           ## 50MB into a 10Mi claim; emptyDir: evicted, OOMKilled, ENOSPC (~1 min)
	@$(RESET) -f $(M)/11-capacity.yaml
	$(K) apply -f $(M)/11-capacity.yaml
	$(READY) pod/cap-pvc
	$(K) exec cap-pvc -- sh -c 'dd if=/dev/zero of=/data/big bs=1M count=50; df -h /data; rm /data/big'
	$(K) wait --for=jsonpath='{.status.phase}'=Failed pod/cap-oom pod/cap-enospc pod/cap-evict --timeout=150s
	$(K) get pod cap-oom -o jsonpath='cap-oom: {.status.containerStatuses[0].state.terminated.reason}{"\n"}'
	$(K) logs cap-enospc
	$(K) get pod cap-evict -o jsonpath='cap-evict: {.status.reason}: {.status.message}{"\n"}'

## Section 16: recipes ----------------------------------------------------
move:               ## hand a volume to a new claim in another namespace, data intact
	@kubectl -n $(NS)-2 delete pod/move-reader pvc/move-new --ignore-not-found --timeout=60s
	@$(RESET) -f $(M)/12-move-old.yaml
	$(K) apply -f $(M)/12-move-old.yaml
	$(READY) pod/move-writer
	@set -e; pv=$$($(K) get pvc move-old -o jsonpath='{.spec.volumeName}'); set -x; \
	kubectl patch pv $$pv -p '{"spec":{"persistentVolumeReclaimPolicy":"Retain"}}'; \
	$(K) delete -f $(M)/12-move-old.yaml; \
	kubectl get pv $$pv; \
	kubectl patch pv $$pv --type merge -p '{"spec":{"claimRef":{"namespace":"$(NS)-2","name":"move-new","uid":null,"resourceVersion":null}}}'; \
	sed "s/PV_NAME/$$pv/" $(M)/12-move-new.yaml | kubectl -n $(NS)-2 apply -f -; \
	kubectl -n $(NS)-2 wait --for=condition=Ready pod/move-reader --timeout=60s; \
	kubectl -n $(NS)-2 exec move-reader -- cat /data/f; \
	kubectl patch pv $$pv -p '{"spec":{"persistentVolumeReclaimPolicy":"Delete"}}'

atomicwrite:        ## the note's Go writeAtomic, with tests (no cluster needed)
	go test -v ./atomicwrite

## Section 12: CSI --------------------------------------------------------
.cache/csi:
	git init -q $@ && git -C $@ fetch -q --depth 1 $(CSI_REPO) $(CSI_REV) && git -C $@ checkout -q FETCH_HEAD || { rm -rf $@; exit 1; }

.cache/snapshotter:
	git init -q $@ && git -C $@ fetch -q --depth 1 $(SNAP_REPO) $(SNAP_REV) && git -C $@ checkout -q FETCH_HEAD || { rm -rf $@; exit 1; }

csi-up: .cache/csi .cache/snapshotter  ## install the CSI demo driver and snapshot controller (needs internet)
	kubectl apply -k .cache/snapshotter/client/config/crd
	kubectl apply -k .cache/snapshotter/deploy/kubernetes/snapshot-controller
	bash .cache/csi/deploy/kubernetes-1.35/deploy.sh
	kubectl -n kube-system rollout status deploy/snapshot-controller --timeout=120s
	kubectl apply -f $(M)/13-csi-classes.yaml

csi:                ## snapshot, overwrite, restore and clone (after `csi-up`)
	@$(RESET) -f $(M)/13-csi-copies.yaml -f $(M)/13-csi-snapshot.yaml -f $(M)/13-csi-source.yaml
	$(K) apply -f $(M)/13-csi-source.yaml
	$(READY) pod/csi-source
	kubectl get csidriver,csinode,volumeattachment
	$(K) exec csi-source -- sh -c 'echo original > /data/f; sync'
	$(K) apply -f $(M)/13-csi-snapshot.yaml
	$(K) wait --for=jsonpath='{.status.readyToUse}'=true volumesnapshot/s1 --timeout=60s
	$(K) exec csi-source -- sh -c 'echo broken > /data/f; sync'
	$(K) apply -f $(M)/13-csi-copies.yaml
	$(READY) pod/csi-restored pod/csi-clone
	@for p in csi-source csi-restored csi-clone; do echo "$$p: $$($(K) exec $$p -- cat /data/f)"; done

expand:             ## grow csi-data to 2Gi while in use, then try to shrink it (after `csi`; up to 2-3 min)
	$(K) patch pvc csi-data -p '{"spec":{"resources":{"requests":{"storage":"2Gi"}}}}'
	$(K) wait --for=jsonpath='{.status.capacity.storage}'=2Gi pvc/csi-data --timeout=240s
	$(EVENTS) | grep -iE 'resiz|expan'
	-$(K) patch pvc csi-data -p '{"spec":{"resources":{"requests":{"storage":"1Gi"}}}}'

immediate-trap:     ## copy Job whose two volumes are on different nodes (after `csi-up`)
	@$(RESET) -f $(M)/14-immediate-copy.yaml -f $(M)/14-immediate-src.yaml
	$(K) apply -f $(M)/14-immediate-src.yaml
	$(READY) pod/trap-src
	$(K) apply -f $(M)/14-immediate-copy.yaml
	$(K) wait --for=jsonpath='{.status.phase}'=Bound pvc/trap-dst --timeout=60s
	@sleep 5
	$(EVENTS) | grep -E 'FailedScheduling +trap-copy'
