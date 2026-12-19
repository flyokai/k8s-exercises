# DevOps with Kubernetes 2026 — exercise helpers.
# Images are built locally and loaded into the k3d nodes (no registry); every
# manifest uses a fixed, non-latest tag with imagePullPolicy: IfNotPresent.
CLUSTER  ?= k3s-exercise
LOG_TAG  ?= 1.7
TODO_TAG ?= 1.5
TODO_PORT ?= 3000
KUBECTL  := kubectl --context k3d-$(CLUSTER)
# Host port -> NodePort 30080 (todo-app-svc), through the k3d load balancer.
# 8081/8082 are taken by another local k3d cluster.
NODEPORT_HOST ?= 8083
# Host port -> port 80 of the k3d load balancer (Traefik ingress controller).
INGRESS_HOST ?= 8084

.PHONY: cluster cluster-delete \
	log-run log-build log-import log-deploy log-restart log-logs log-open log-delete \
	todo-run todo-build todo-import todo-deploy todo-restart todo-logs todo-forward todo-open todo-delete

## Cluster ---------------------------------------------------------------
cluster:            ## create k3d cluster with 2 agents (no-op if it exists)
	k3d cluster get $(CLUSTER) >/dev/null 2>&1 || k3d cluster create $(CLUSTER) -a 2 \
		-p $(NODEPORT_HOST):30080@loadbalancer \
		-p $(INGRESS_HOST):80@loadbalancer
	kubectl config use-context k3d-$(CLUSTER)

cluster-delete:
	k3d cluster delete $(CLUSTER)

## log-output ------------------------------------------------------------
log-run:            ## run locally
	go run ./log-output

log-build:          ## build image (context = repo root)
	docker build -f log-output/Dockerfile -t log-output:$(LOG_TAG) .

log-import: log-build
	k3d image import log-output:$(LOG_TAG) -c $(CLUSTER)

log-deploy: log-import  ## deployment + ClusterIP service + ingress (exercises 1.3, 1.7)
	$(KUBECTL) apply -f log-output/manifests/
	$(KUBECTL) rollout status deployment/log-output-dep

log-restart:
	$(KUBECTL) rollout restart deployment/log-output-dep
	$(KUBECTL) rollout status deployment/log-output-dep

log-logs:
	$(KUBECTL) logs -f deployment/log-output-dep

log-open:           ## curl the status endpoint through the Traefik ingress (exercise 1.7)
	curl -s http://localhost:$(INGRESS_HOST)/

log-delete:
	$(KUBECTL) delete -f log-output/manifests/ --ignore-not-found

## todo-app (project) ----------------------------------------------------
todo-run:           ## run locally
	PORT=$(TODO_PORT) go run ./todo-app

todo-build:         ## build image (context = repo root)
	docker build -f todo-app/Dockerfile -t todo-app:$(TODO_TAG) .

todo-import: todo-build
	k3d image import todo-app:$(TODO_TAG) -c $(CLUSTER)

todo-deploy: todo-import  ## deployment + NodePort service (exercises 1.4-1.6)
	$(KUBECTL) apply -f todo-app/manifests/
	$(KUBECTL) rollout status deployment/todo-app-dep

todo-restart:
	$(KUBECTL) rollout restart deployment/todo-app-dep
	$(KUBECTL) rollout status deployment/todo-app-dep

todo-logs:
	$(KUBECTL) logs -f deployment/todo-app-dep

todo-forward:       ## port-forward localhost:$(TODO_PORT) -> pod port 3000 (exercise 1.5)
	$(KUBECTL) port-forward deployment/todo-app-dep $(TODO_PORT):3000

todo-open:          ## curl the app through the NodePort (exercise 1.6)
	curl -s http://localhost:$(NODEPORT_HOST)/

todo-delete:
	$(KUBECTL) delete -f todo-app/manifests/ --ignore-not-found
