# netlab: the scratch setup behind every (lab) capture in
# brain-vault/k8s/networking/net-05-k8s-services-dns.md (section 5.14).
# Targets follow the chapter's sections. Run `make help` for the list.
CLUSTER ?= k3s-default
NS      := netlab
KUBECTL := kubectl --context k3d-$(CLUSTER) -n $(NS)
EXEC    := $(KUBECTL) exec client --
# Node the client pod runs on (k3d node container == node name); iptables and
# conntrack are read there because that node's rules handle the client's packets.
NODE     = $$($(KUBECTL) get pod client -o jsonpath='{.spec.nodeName}')
# Pod to make unready/ready again; default: the first echo pod.
POD     ?= $$($(KUBECTL) get pod -l app=echo -o jsonpath='{.items[0].metadata.name}')

.PHONY: help up wait down status \
	roster unready ready \
	rules conntrack timeout refused scale-back \
	balance per-connection affinity \
	nodeport local svc-reset \
	headless legacy dns dns-trace

help:               ## list targets
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | sed 's/:.*## /\t/' | expand -t 20

## Setup -----------------------------------------------------------------
up:                 ## create the namespace and everything in it, wait until ready
	kubectl --context k3d-$(CLUSTER) apply -f manifests/namespace.yaml
	kubectl --context k3d-$(CLUSTER) apply -f manifests/
	$(MAKE) --no-print-directory wait

wait:
	$(KUBECTL) rollout status deploy/echo --timeout=120s
	$(KUBECTL) wait pod/client --for=condition=Ready --timeout=120s

down:               ## delete the namespace (clean up)
	kubectl --context k3d-$(CLUSTER) delete ns $(NS) --ignore-not-found

status:             ## pods with IPs and nodes, Services, EndpointSlices
	$(KUBECTL) get pods -o wide
	$(KUBECTL) get svc
	$(KUBECTL) get endpointslice

## 5.3 Roster and readiness ---------------------------------------------
roster:             ## echo-svc's EndpointSlice(s), full YAML
	$(KUBECTL) get endpointslice -l kubernetes.io/service-name=echo-svc -o yaml

unready:            ## make POD fail its readiness probe (default: first echo pod)
	@ip=$$($(KUBECTL) get pod $(POD) -o jsonpath='{.status.podIP}'); \
	echo "$(POD) $$ip -> /health returns 500"; \
	$(EXEC) curl -s -X POST -d 500 http://$$ip:8080/health; \
	sleep 4; $(KUBECTL) get endpointslice -l kubernetes.io/service-name=echo-svc \
	  -o jsonpath='{range .items[*].endpoints[*]}{.addresses[0]}  ready={.conditions.ready} serving={.conditions.serving} terminating={.conditions.terminating}{"\n"}{end}'

ready:              ## make POD healthy again
	@ip=$$($(KUBECTL) get pod $(POD) -o jsonpath='{.status.podIP}'); \
	$(EXEC) curl -s -X POST -d 200 http://$$ip:8080/health; \
	echo "$(POD) $$ip -> /health returns 200"

## 5.5 Rules, conntrack, failure signatures ------------------------------
rules:              ## echo-svc's iptables chains on the client's node
	@n=$(NODE); echo "# node $$n"; \
	docker exec $$n iptables -t nat -S KUBE-SERVICES | grep netlab; \
	svc=$$(docker exec $$n iptables -t nat -S KUBE-SERVICES | grep 'netlab/echo-svc:web cluster IP' | grep -o 'KUBE-SVC-[A-Z0-9]*'); \
	docker exec $$n iptables -t nat -S $$svc

conntrack:          ## make one request, then list conntrack entries for the ClusterIP
	@cip=$$($(KUBECTL) get svc echo-svc -o jsonpath='{.spec.clusterIP}'); \
	$(EXEC) curl -s -o /dev/null echo-svc/; \
	docker exec $(NODE) conntrack -L -d $$cip 2>/dev/null

timeout:            ## wrong port on the ClusterIP: no rule matches, so it times out
	-$(EXEC) curl -m3 echo-svc:8080

refused:            ## Service with zero endpoints: REJECT rule, connection refused
	$(KUBECTL) scale deploy echo --replicas=0
	sleep 3
	-$(EXEC) curl -m3 echo-svc
	$(MAKE) --no-print-directory scale-back

scale-back:
	$(KUBECTL) scale deploy echo --replicas=3
	$(KUBECTL) rollout status deploy/echo --timeout=120s

## 5.6 Load balancing ----------------------------------------------------
balance:            ## 12 separate connections, count which pod answered
	$(EXEC) sh -c 'for i in $$(seq 1 12); do curl -s echo-svc/ | grep Hostname; done | sort | uniq -c'

per-connection:     ## 4 requests on ONE keep-alive connection: same pod 4 times
	$(EXEC) sh -c 'curl -s echo-svc/ echo-svc/ echo-svc/ echo-svc/ | grep Hostname'

affinity:           ## sessionAffinity: ClientIP, then 8 connections (all one pod)
	$(KUBECTL) patch svc echo-svc -p '{"spec":{"sessionAffinity":"ClientIP"}}'
	sleep 2
	$(EXEC) sh -c 'for i in $$(seq 1 8); do curl -s echo-svc/ | grep Hostname; done | sort | uniq -c'

## 5.8 / 5.9 NodePort and traffic policy (run from the laptop) ----------
nodeport:           ## switch echo-svc to NodePort and curl every node from the laptop
	$(KUBECTL) patch svc echo-svc -p '{"spec":{"type":"NodePort"}}'
	@sleep 2; port=$$($(KUBECTL) get svc echo-svc -o jsonpath='{.spec.ports[0].nodePort}'); \
	for ip in $$(kubectl --context k3d-$(CLUSTER) get nodes -o jsonpath='{range .items[*]}{.status.addresses[?(@.type=="InternalIP")].address}{" "}{end}'); do \
	  echo "== $$ip:$$port"; curl -s -m3 $$ip:$$port | grep -E 'Hostname|RemoteAddr'; done

local:              ## externalTrafficPolicy: Local, then the same curls (real client IP)
	$(KUBECTL) patch svc echo-svc -p '{"spec":{"type":"NodePort","externalTrafficPolicy":"Local"}}'
	@sleep 2; port=$$($(KUBECTL) get svc echo-svc -o jsonpath='{.spec.ports[0].nodePort}'); \
	for ip in $$(kubectl --context k3d-$(CLUSTER) get nodes -o jsonpath='{range .items[*]}{.status.addresses[?(@.type=="InternalIP")].address}{" "}{end}'); do \
	  echo "== $$ip:$$port"; curl -s -m3 $$ip:$$port | grep -E 'Hostname|RemoteAddr' || echo "(no local pod: dropped)"; done

svc-reset:          ## undo nodeport/local/affinity: echo-svc back to plain ClusterIP
	$(KUBECTL) patch svc echo-svc --type merge \
	  -p '{"spec":{"type":"ClusterIP","externalTrafficPolicy":null,"sessionAffinity":"None"}}'

## 5.8 Headless and selectorless -----------------------------------------
headless:           ## A records of the headless Service (ready pod IPs)
	$(EXEC) dig +noall +answer echo-headless.$(NS).svc.cluster.local

legacy:             ## hand-written roster: legacy-web -> example.com's IP
	$(EXEC) curl -s -o /dev/null -w '%{http_code} via %{remote_ip}\n' -H 'Host: example.com' http://legacy-web/
	docker exec $(NODE) iptables -t nat -S | grep 'netlab/legacy-web:http' | grep DNAT

## 5.10 DNS ---------------------------------------------------------------
dns:                ## the names a Service gets, plus ExternalName
	$(EXEC) cat /etc/resolv.conf
	$(EXEC) dig +noall +answer echo-svc.$(NS).svc.cluster.local
	$(EXEC) dig +noall +answer SRV _web._tcp.echo-svc.$(NS).svc.cluster.local
	$(EXEC) dig +noall +answer ext.$(NS).svc.cluster.local

dns-trace:          ## watch ndots:5 walk the search list for example.com
	$(EXEC) sh -c 'timeout 5 tcpdump -nl -i eth0 udp port 53 & sleep 1; curl -s -o /dev/null example.com; wait'
