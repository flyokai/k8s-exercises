# DevOps with Kubernetes 2026 — exercise helpers.
CLUSTER  ?= k3s-default
LOG_TAG  ?= 1.1
TODO_TAG ?= 1.2
TODO_PORT ?= 3000

.PHONY: cluster cluster-delete \
	log-run log-build log-import log-deploy log-logs log-delete \
	todo-run todo-build todo-import todo-deploy todo-logs todo-delete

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

log-import: log-build   ## load local image into k3d nodes (no registry needed)
	k3d image import log-output:$(LOG_TAG) -c $(CLUSTER)

# Non-":latest" tag => imagePullPolicy defaults to IfNotPresent, so the imported image is used.
log-deploy: log-import  ## imperative deployment (exercise 1.1)
	kubectl create deployment log-output-dep --image=log-output:$(LOG_TAG) --dry-run=client -o yaml | kubectl apply -f -
	kubectl rollout status deployment/log-output-dep

log-logs:
	kubectl logs -f deployment/log-output-dep

log-delete:
	kubectl delete deployment log-output-dep --ignore-not-found

## todo-app (project) ----------------------------------------------------
todo-run:           ## run locally
	PORT=$(TODO_PORT) go run ./todo-app

todo-build:         ## build image (context = repo root)
	docker build -f todo-app/Dockerfile -t todo-app:$(TODO_TAG) .

todo-import: todo-build   ## load local image into k3d nodes (no registry needed)
	k3d image import todo-app:$(TODO_TAG) -c $(CLUSTER)

# Non-":latest" tag => imagePullPolicy defaults to IfNotPresent, so the imported image is used.
todo-deploy: todo-import  ## imperative deployment (exercise 1.2)
	kubectl create deployment todo-app-dep --image=todo-app:$(TODO_TAG) --dry-run=client -o yaml | kubectl apply -f -
	kubectl set env deployment/todo-app-dep PORT=$(TODO_PORT)
	kubectl rollout status deployment/todo-app-dep

todo-logs:
	kubectl logs -f deployment/todo-app-dep

todo-delete:
	kubectl delete deployment todo-app-dep --ignore-not-found
