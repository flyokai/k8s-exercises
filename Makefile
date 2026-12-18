# DevOps with Kubernetes 2026 — exercise helpers.
# Images are built locally and loaded into the k3d nodes (no registry); every
# manifest uses a fixed, non-latest tag with imagePullPolicy: IfNotPresent.
CLUSTER  ?= k3s-default
LOG_TAG  ?= 1.3
TODO_TAG ?= 1.4
TODO_PORT ?= 3000

.PHONY: cluster cluster-delete \
	log-run log-build log-import log-deploy log-restart log-logs log-delete \
	todo-run todo-build todo-import todo-deploy todo-restart todo-logs todo-delete

## Cluster ---------------------------------------------------------------
cluster:            ## create k3d cluster with 2 agents (no-op if it exists)
	k3d cluster get $(CLUSTER) >/dev/null 2>&1 || k3d cluster create $(CLUSTER) -a 2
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

log-deploy: log-import  ## declarative deployment (exercise 1.3)
	kubectl apply -f log-output/manifests/deployment.yaml
	kubectl rollout status deployment/log-output-dep

log-restart:
	kubectl rollout restart deployment/log-output-dep
	kubectl rollout status deployment/log-output-dep

log-logs:
	kubectl logs -f deployment/log-output-dep

log-delete:
	kubectl delete -f log-output/manifests/deployment.yaml --ignore-not-found

## todo-app (project) ----------------------------------------------------
todo-run:           ## run locally
	PORT=$(TODO_PORT) go run ./todo-app

todo-build:         ## build image (context = repo root)
	docker build -f todo-app/Dockerfile -t todo-app:$(TODO_TAG) .

todo-import: todo-build
	k3d image import todo-app:$(TODO_TAG) -c $(CLUSTER)

todo-deploy: todo-import  ## declarative deployment (exercise 1.4)
	kubectl apply -f todo-app/manifests/deployment.yaml
	kubectl rollout status deployment/todo-app-dep

todo-restart:
	kubectl rollout restart deployment/todo-app-dep
	kubectl rollout status deployment/todo-app-dep

todo-logs:
	kubectl logs -f deployment/todo-app-dep

todo-delete:
	kubectl delete -f todo-app/manifests/deployment.yaml --ignore-not-found
