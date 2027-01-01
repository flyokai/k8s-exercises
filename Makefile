# DevOps with Kubernetes 2026 — exercise helpers.
# Images are built locally and loaded into the k3d nodes (no registry); every
# manifest uses a fixed, non-latest tag with imagePullPolicy: IfNotPresent.
CLUSTER  ?= k3s-exercise
LOG_TAG  ?= 2.5
TODO_TAG ?= 2.6
BACKEND_TAG ?= 2.10
REMINDER_TAG ?= 2.9
PING_TAG ?= 3.4
TODO_PORT ?= 3000
KUBECTL  := kubectl --context k3d-$(CLUSTER)
# Namespace of log-output and ping-pong (exercise 2.3); the manifests set it too.
EX_KUBECTL := $(KUBECTL) -n exercises
# Namespace of the project: todo-app, todo-backend and their PVC (exercise 2.4).
PROJECT_KUBECTL := $(KUBECTL) -n project
# Host port -> port 80 of the k3d load balancer (Traefik ingress controller).
# 8081/8082 are taken by another local k3d cluster.
INGRESS_HOST ?= 8084
# Host name the todo-app Ingress matches (log-output owns "/" on the default host).
TODO_HOST ?= todo.localhost
# Node holding the local PersistentVolumes (must match nodeAffinity in volumes/*-pv.yaml).
VOLUME_NODE ?= k3d-$(CLUSTER)-agent-0
# Local stand-in for the persistent volume: todo-run caches its image here (git-ignored).
LOCAL_FILES ?= $(CURDIR)/.files
# Configuration for todo-run and backend-run; the cluster uses the ConfigMaps (exercise 2.6).
IMAGE_URL ?= https://picsum.photos/1200
IMAGE_TTL ?= 10m
MAX_TODO_LENGTH ?= 140

.PHONY: cluster cluster-delete namespaces volumes volumes-delete db-run \
	log-run log-build log-import log-deploy log-restart log-logs log-open log-delete \
	todo-run todo-build todo-import todo-deploy todo-restart todo-logs todo-forward todo-open todo-crash todo-delete \
	backend-run backend-build backend-import backend-secret backend-deploy backend-restart backend-logs backend-delete \
	reminder-run reminder-build reminder-import reminder-deploy reminder-now reminder-logs reminder-delete \
	project-deploy \
	monitoring-deploy monitoring-status grafana-forward monitoring-delete \
	ping-run ping-build ping-import ping-secret ping-deploy ping-restart ping-logs ping-open ping-delete \
	gke-setup gke-cluster gke-gateway-api gke-credentials gke-cluster-delete gke-leftovers gke-disk-delete gke-lb-delete gke-ping-push gke-ping-deploy gke-log-push gke-gateway gke-log-deploy gke-open gke-ping-delete \
	gke-project-push gke-project-deploy gke-project-open gke-project-delete gke-github-setup

## Cluster ---------------------------------------------------------------
cluster:            ## create k3d cluster with 2 agents (no-op if it exists)
	k3d cluster get $(CLUSTER) >/dev/null 2>&1 || k3d cluster create $(CLUSTER) -a 2 \
		-p $(INGRESS_HOST):80@loadbalancer
	kubectl config use-context k3d-$(CLUSTER)

cluster-delete:
	k3d cluster delete $(CLUSTER)

## Namespaces ------------------------------------------------------------
namespaces:         ## create the namespaces (exercises 2.3, 2.4)
	$(KUBECTL) apply -f namespaces/

## Storage (cluster-admin side) ------------------------------------------
# The apps run as distroless nonroot (uid 65532), so the root-owned directory
# on the node is made world-writable.
volumes: namespaces ## create PV directories on $(VOLUME_NODE), apply PVs + PVCs (exercise 1.12)
	docker exec $(VOLUME_NODE) sh -c 'mkdir -p /tmp/kube/todo-app && chmod 0777 /tmp/kube/todo-app'
	$(PROJECT_KUBECTL) apply -k volumes/

volumes-delete:     ## delete PVCs + PVs; the files stay on the node (reclaim policy Retain)
	$(PROJECT_KUBECTL) delete -k volumes/ --ignore-not-found

## Local database -------------------------------------------------------
# Throwaway Postgres for local runs only; the password protects nothing.
LOCAL_DB_ENV := PGHOST=localhost PGPORT=5433 PGUSER=postgres PGPASSWORD=local PGDATABASE=postgres
db-run:             ## Postgres in Docker on localhost:5433 for ping-run and backend-run; the data is lost on exit
	docker run --rm --name k8s-exercises-db -e POSTGRES_PASSWORD=local -p 127.0.0.1:5433:5432 postgres:18.1-alpine

## log-output ------------------------------------------------------------
log-run:            ## run writer + reader locally, sharing a temp file; ping count from ping-run on port 3001
	@dir=$$(mktemp -d); f=$$dir/log.txt; w=; r=; \
	echo "file: $$f  reader: http://localhost:3000/"; \
	trap 'pkill -TERM -P "$$w,$$r" 2>/dev/null; kill $$w $$r 2>/dev/null; wait; rm -rf "$$dir"' EXIT; \
	trap 'exit 130' INT TERM; \
	echo "this text is from file" > $$dir/information.txt; \
	FILE_PATH=$$f go run ./log-output/writer & w=$$!; \
	FILE_PATH=$$f INFO_PATH=$$dir/information.txt MESSAGE="hello world" PINGPONG_URL=http://localhost:3001/pings PORT=3000 go run ./log-output/reader & r=$$!; \
	wait

log-build:          ## build writer + reader images (context = repo root)
	docker build -f log-output/writer/Dockerfile -t log-output-writer:$(LOG_TAG) .
	docker build -f log-output/reader/Dockerfile -t log-output-reader:$(LOG_TAG) .

log-import: log-build
	k3d image import log-output-writer:$(LOG_TAG) log-output-reader:$(LOG_TAG) -c $(CLUSTER)

log-deploy: log-import namespaces  ## two-container deployment + configmap + service + ingress (1.3, 1.7, 1.10, 2.1, 2.3, 2.5)
	$(EX_KUBECTL) apply -k log-output/manifests/
	$(EX_KUBECTL) rollout status deployment/log-output-dep

log-restart:
	$(EX_KUBECTL) rollout restart deployment/log-output-dep
	$(EX_KUBECTL) rollout status deployment/log-output-dep

log-logs:           ## follow both containers' logs
	$(EX_KUBECTL) logs -f deployment/log-output-dep --all-containers --prefix

log-open:           ## curl the status endpoint through the Traefik ingress (exercise 1.7)
	curl -s http://localhost:$(INGRESS_HOST)/

log-delete:
	$(EX_KUBECTL) delete -k log-output/manifests/ --ignore-not-found

## todo-app (project) ----------------------------------------------------
todo-run:           ## run locally, image cached in $(LOCAL_FILES)/image.jpg; todos from backend-run on port 3002
	PORT=$(TODO_PORT) TODO_BACKEND_URL=http://localhost:3002/todos IMAGE_PATH=$(LOCAL_FILES)/image.jpg \
		IMAGE_URL=$(IMAGE_URL) IMAGE_TTL=$(IMAGE_TTL) MAX_TODO_LENGTH=$(MAX_TODO_LENGTH) go run ./todo-app

todo-build:         ## build image (context = repo root)
	docker build -f todo-app/Dockerfile -t todo-app:$(TODO_TAG) .

todo-import: todo-build
	k3d image import todo-app:$(TODO_TAG) -c $(CLUSTER)

todo-deploy: todo-import volumes  ## deployment on its PVC + ClusterIP service + ingress (exercises 1.4-1.8, 1.12, 2.4, 2.6)
	$(PROJECT_KUBECTL) apply -k todo-app/manifests/
	$(PROJECT_KUBECTL) rollout status deployment/todo-app-dep

todo-restart:
	$(PROJECT_KUBECTL) rollout restart deployment/todo-app-dep
	$(PROJECT_KUBECTL) rollout status deployment/todo-app-dep

todo-logs:
	$(PROJECT_KUBECTL) logs -f deployment/todo-app-dep

todo-forward:       ## port-forward localhost:$(TODO_PORT) -> pod port 3000 (exercise 1.5)
	$(PROJECT_KUBECTL) port-forward deployment/todo-app-dep $(TODO_PORT):3000

todo-open:          ## curl the app through the Traefik ingress (exercise 1.8)
	curl -s http://$(TODO_HOST):$(INGRESS_HOST)/

todo-crash:         ## POST /shutdown: the container exits and restarts, the cached image stays (exercise 1.12)
	curl -s -X POST -o /dev/null -w '%{http_code}\n' http://$(TODO_HOST):$(INGRESS_HOST)/shutdown

todo-delete:
	$(PROJECT_KUBECTL) delete -k todo-app/manifests/ --ignore-not-found

## todo-backend (project) ------------------------------------------------
backend-run:        ## run locally on port 3002 (needs db-run)
	$(LOCAL_DB_ENV) PORT=3002 MAX_TODO_LENGTH=$(MAX_TODO_LENGTH) go run ./todo-backend

backend-build:      ## build image (context = repo root)
	docker build -f todo-backend/Dockerfile -t todo-backend:$(BACKEND_TAG) .

backend-import: backend-build
	k3d image import todo-backend:$(BACKEND_TAG) -c $(CLUSTER)

# Created once, like ping-secret.
backend-secret: namespaces  ## random database password in the Secret todo-backend-db, unless it exists (2.8)
	@$(PROJECT_KUBECTL) get secret todo-backend-db >/dev/null 2>&1 || \
		$(PROJECT_KUBECTL) create secret generic todo-backend-db --from-literal=PGPASSWORD=$$(openssl rand -hex 24)

backend-deploy: backend-import backend-secret  ## Postgres + deployment + ClusterIP service (exercises 2.2, 2.4, 2.6, 2.8)
	$(PROJECT_KUBECTL) apply -k todo-backend/manifests/
	$(PROJECT_KUBECTL) rollout status statefulset/todo-backend-db
	$(PROJECT_KUBECTL) rollout status deployment/todo-backend-dep

backend-restart:
	$(PROJECT_KUBECTL) rollout restart deployment/todo-backend-dep
	$(PROJECT_KUBECTL) rollout status deployment/todo-backend-dep

backend-logs:
	$(PROJECT_KUBECTL) logs -f deployment/todo-backend-dep

backend-delete:     ## the Secret and the database volume stay
	$(PROJECT_KUBECTL) delete -k todo-backend/manifests/ --ignore-not-found

## todo-reminder (project) -----------------------------------------------
reminder-run:       ## run once locally, against backend-run on port 3002
	RANDOM_ARTICLE_URL=https://en.wikipedia.org/wiki/Special:Random TODO_BACKEND_URL=http://localhost:3002/todos \
		go run ./todo-reminder

reminder-build:     ## build image (context = repo root)
	docker build -f todo-reminder/Dockerfile -t todo-reminder:$(REMINDER_TAG) .

reminder-import: reminder-build
	k3d image import todo-reminder:$(REMINDER_TAG) -c $(CLUSTER)

reminder-deploy: reminder-import namespaces  ## hourly CronJob (exercise 2.9)
	$(PROJECT_KUBECTL) apply -k todo-reminder/manifests/

reminder-now:       ## run the CronJob's job once, without waiting for the next hour
	$(PROJECT_KUBECTL) create job --from=cronjob/todo-reminder todo-reminder-manual-$$(date +%s)

reminder-logs:      ## logs of the jobs that are still kept
	$(PROJECT_KUBECTL) logs -l batch.kubernetes.io/job-name --prefix

reminder-delete:
	$(PROJECT_KUBECTL) delete -k todo-reminder/manifests/ --ignore-not-found

## The whole project (exercise 3.5) ---------------------------------------
project-deploy: todo-import backend-import reminder-import volumes backend-secret  ## todo-app, todo-backend and todo-reminder at once
	$(PROJECT_KUBECTL) apply -k project/k3d/
	$(PROJECT_KUBECTL) rollout status statefulset/todo-backend-db
	$(PROJECT_KUBECTL) rollout status deployment/todo-backend-dep
	$(PROJECT_KUBECTL) rollout status deployment/todo-app-dep

## Monitoring (exercise 2.10) --------------------------------------------
# Helm is built from source into bin/ (git-ignored); HELM=helm uses an installed one.
HELM_VERSION ?= v4.3.3
HELM ?= $(CURDIR)/bin/helm
MON_HELM = $(HELM) --kube-context k3d-$(CLUSTER) --namespace monitoring
PROM_CHARTS := https://prometheus-community.github.io/helm-charts
GRAFANA_CHARTS := https://grafana.github.io/helm-charts
# The grafana chart moved here; the one in grafana.github.io is deprecated.
GRAFANA_COMMUNITY_CHARTS := https://grafana-community.github.io/helm-charts
GRAFANA_PORT ?= 3030

$(CURDIR)/bin/helm:
	GOBIN=$(CURDIR)/bin go install helm.sh/helm/v4/cmd/helm@$(HELM_VERSION)

# Storage first, then the log collector and Grafana, which connect to it.
monitoring-deploy: $(HELM)  ## Prometheus, Loki, Alloy and Grafana in the namespace monitoring
	$(MON_HELM) upgrade --install prom prometheus --repo $(PROM_CHARTS) --version 31.3.4 \
		--create-namespace --values monitoring/prom-values.yaml --wait --timeout 5m
	$(MON_HELM) upgrade --install loki loki --repo $(GRAFANA_CHARTS) --version 7.8.0 \
		--values monitoring/loki-values.yaml --wait --timeout 5m
	$(MON_HELM) upgrade --install k8smon k8s-monitoring --repo $(GRAFANA_CHARTS) --version 4.6.4 \
		--values monitoring/k8smon-values.yaml --wait --timeout 5m
	$(MON_HELM) upgrade --install grafana grafana --repo $(GRAFANA_COMMUNITY_CHARTS) --version 15.7.1 \
		--values monitoring/grafana-values.yaml --wait --timeout 5m

monitoring-status: $(HELM)
	$(MON_HELM) list
	$(KUBECTL) get pods,svc,pvc -n monitoring

grafana-forward:    ## Grafana on http://localhost:$(GRAFANA_PORT), login admin / admin
	$(KUBECTL) port-forward -n monitoring svc/grafana $(GRAFANA_PORT):80

monitoring-delete: $(HELM)  ## uninstall the four releases, with the stored metrics and logs
	$(MON_HELM) uninstall grafana k8smon loki prom --ignore-not-found

## ping-pong -------------------------------------------------------------
ping-run:           ## run locally on port 3001 (needs db-run)
	$(LOCAL_DB_ENV) PORT=3001 go run ./ping-pong

ping-build:         ## build image (context = repo root)
	docker build -f ping-pong/Dockerfile -t ping-pong:$(PING_TAG) .

ping-import: ping-build
	k3d image import ping-pong:$(PING_TAG) -c $(CLUSTER)

# The volume keeps the password it was initialised with, so the Secret is only created once.
ping-secret: namespaces  ## random database password in the Secret ping-pong-db, unless it exists (2.7)
	@$(EX_KUBECTL) get secret ping-pong-db >/dev/null 2>&1 || \
		$(EX_KUBECTL) create secret generic ping-pong-db --from-literal=PGPASSWORD=$$(openssl rand -hex 24)

ping-deploy: ping-import ping-secret  ## Postgres + deployment + ClusterIP service + /pingpong ingress (1.9, 2.1, 2.3, 2.7)
	$(EX_KUBECTL) apply -k ping-pong/manifests/
	$(EX_KUBECTL) rollout status statefulset/ping-pong-db
	$(EX_KUBECTL) rollout status deployment/ping-pong-dep

ping-restart:
	$(EX_KUBECTL) rollout restart deployment/ping-pong-dep
	$(EX_KUBECTL) rollout status deployment/ping-pong-dep

ping-logs:
	$(EX_KUBECTL) logs -f deployment/ping-pong-dep

ping-open:          ## curl /pingpong through the Traefik ingress (exercise 1.9)
	curl -s http://localhost:$(INGRESS_HOST)/pingpong

ping-delete:        ## the Secret and the database volume stay
	$(EX_KUBECTL) delete -k ping-pong/manifests/ --ignore-not-found

## Google Kubernetes Engine (exercises 3.1-3.6) --------------------------
# The cluster, its disks and its load balancers cost money: run gke-ping-delete,
# gke-project-delete and gke-cluster-delete when done. Every command names the project and the
# context, so the current gcloud project and kubectl context don't matter.
GKE_PROJECT ?= fly-k8s-mooc
GKE_REGION ?= europe-north1
GKE_ZONE ?= $(GKE_REGION)-b
GKE_CLUSTER ?= dwk-cluster
GKE_NODES ?= 3
GCLOUD := gcloud --project $(GKE_PROJECT)
GKE_KUBECTL := kubectl --context gke_$(GKE_PROJECT)_$(GKE_ZONE)_$(GKE_CLUSTER)
GKE_EX_KUBECTL := $(GKE_KUBECTL) -n exercises
GKE_PROJECT_KUBECTL := $(GKE_KUBECTL) -n project
# The same registry is in ping-pong/gke, log-output/gke and project/gke (kustomization.yaml).
GKE_REGISTRY := $(GKE_REGION)-docker.pkg.dev/$(GKE_PROJECT)/k8s-exercises

# Nodes pull images as the Compute Engine default service account, which has no
# roles in newer projects: without the grant the pull fails with 403 Forbidden.
gke-setup:          ## once per project: enable the APIs, create the image registry, let docker push and the nodes pull
	$(GCLOUD) services enable container.googleapis.com artifactregistry.googleapis.com
	$(GCLOUD) artifacts repositories describe k8s-exercises --location $(GKE_REGION) >/dev/null 2>&1 || \
		$(GCLOUD) artifacts repositories create k8s-exercises --repository-format docker --location $(GKE_REGION)
	gcloud auth configure-docker $(GKE_REGION)-docker.pkg.dev --quiet
	number=$$($(GCLOUD) projects describe $(GKE_PROJECT) --format='value(projectNumber)') && \
		$(GCLOUD) artifacts repositories add-iam-policy-binding k8s-exercises --location $(GKE_REGION) \
			--member serviceAccount:$$number-compute@developer.gserviceaccount.com \
			--role roles/artifactregistry.reader

gke-cluster:        ## create the cluster (takes minutes) and its kubectl context
	$(GCLOUD) container clusters create $(GKE_CLUSTER) --zone $(GKE_ZONE) \
		--num-nodes $(GKE_NODES) --machine-type e2-small --disk-size 32 \
		--gateway-api standard

gke-gateway-api:    ## turn on the Gateway API in a cluster created without it (takes minutes)
	$(GCLOUD) container clusters update $(GKE_CLUSTER) --zone $(GKE_ZONE) --gateway-api standard

gke-credentials:    ## recreate the kubectl context of an existing cluster (gke-cluster already creates it)
	$(GCLOUD) container clusters get-credentials $(GKE_CLUSTER) --zone $(GKE_ZONE)

gke-cluster-delete: ## delete the cluster; run gke-ping-delete and gke-project-delete first
	$(GCLOUD) container clusters delete $(GKE_CLUSTER) --zone $(GKE_ZONE)

gke-leftovers:      ## disks and load balancers that still cost money
	$(GCLOUD) compute disks list
	$(GCLOUD) compute forwarding-rules list

gke-disk-delete:    ## delete a leftover disk for good: make gke-disk-delete DISK=<name from gke-leftovers>
	@test -n "$(DISK)" || { echo "usage: make gke-disk-delete DISK=<name>"; exit 1; }
	$(GCLOUD) compute disks delete $(DISK) --zone $(GKE_ZONE)

# A Service's load balancer is regional, a Gateway's is global (no REGION in gke-leftovers).
LB_SCOPE ?= --region $(GKE_REGION)
gke-lb-delete:      ## delete a leftover load balancer: make gke-lb-delete LB=<name from gke-leftovers> [LB_SCOPE=--global]
	@test -n "$(LB)" || { echo "usage: make gke-lb-delete LB=<name> [LB_SCOPE=--global]"; exit 1; }
	$(GCLOUD) compute forwarding-rules delete $(LB) $(LB_SCOPE)

gke-ping-push: ping-build
	docker tag ping-pong:$(PING_TAG) $(GKE_REGISTRY)/ping-pong:$(PING_TAG)
	docker push $(GKE_REGISTRY)/ping-pong:$(PING_TAG)

gke-log-push: log-build
	docker tag log-output-writer:$(LOG_TAG) $(GKE_REGISTRY)/log-output-writer:$(LOG_TAG)
	docker tag log-output-reader:$(LOG_TAG) $(GKE_REGISTRY)/log-output-reader:$(LOG_TAG)
	docker push $(GKE_REGISTRY)/log-output-writer:$(LOG_TAG)
	docker push $(GKE_REGISTRY)/log-output-reader:$(LOG_TAG)

gke-ping-deploy: gke-ping-push  ## ping-pong + Postgres; the Gateway comes with gke-log-deploy
	$(GKE_KUBECTL) apply -f namespaces/exercises.yaml
	@$(GKE_EX_KUBECTL) get secret ping-pong-db >/dev/null 2>&1 || \
		$(GKE_EX_KUBECTL) create secret generic ping-pong-db --from-literal=PGPASSWORD=$$(openssl rand -hex 24)
	$(GKE_EX_KUBECTL) apply -k ping-pong/gke/
	$(GKE_EX_KUBECTL) rollout status statefulset/ping-pong-db
	$(GKE_EX_KUBECTL) rollout status deployment/ping-pong-dep

gke-gateway:        ## the load balancer both apps attach their HTTPRoute to (3.3)
	$(GKE_KUBECTL) apply -f namespaces/exercises.yaml
	$(GKE_EX_KUBECTL) apply -f gateway/

gke-log-deploy: gke-log-push gke-gateway  ## log-output + the Gateway of both apps; run gke-ping-deploy first
	$(GKE_EX_KUBECTL) apply -k log-output/gke/
	$(GKE_EX_KUBECTL) rollout status deployment/log-output-dep
	$(GKE_EX_KUBECTL) wait --for=condition=Programmed gateway/exercises-gateway --timeout=10m

# The load balancer needs some minutes after it gets its IP; until then it
# answers 404 or 502, or not at all.
gke-open:           ## curl / and /pingpong through the Gateway
	@ip=$$($(GKE_EX_KUBECTL) get gateway exercises-gateway -o jsonpath='{.status.addresses[0].value}'); \
	for path in / /pingpong; do \
		echo "http://$$ip$$path"; curl -sS --fail -m 10 "http://$$ip$$path" || exit 1; \
	done

gke-ping-delete:    ## delete the namespace: both apps, the load balancer, the database disk and the Secret
	$(GKE_KUBECTL) delete namespace exercises --ignore-not-found

# The project (exercise 3.5). It doesn't need the apps above.
gke-project-push: todo-build backend-build reminder-build
	for image in todo-app:$(TODO_TAG) todo-backend:$(BACKEND_TAG) todo-reminder:$(REMINDER_TAG); do \
		docker tag $$image $(GKE_REGISTRY)/$$image && docker push $(GKE_REGISTRY)/$$image || exit 1; \
	done

gke-project-deploy: gke-project-push  ## todo-app, todo-backend, todo-reminder, Postgres and the project's own Gateway
	$(GKE_KUBECTL) apply -f namespaces/project.yaml
	@$(GKE_PROJECT_KUBECTL) get secret todo-backend-db >/dev/null 2>&1 || \
		$(GKE_PROJECT_KUBECTL) create secret generic todo-backend-db --from-literal=PGPASSWORD=$$(openssl rand -hex 24)
	$(GKE_PROJECT_KUBECTL) apply -k project/gke/
	$(GKE_PROJECT_KUBECTL) rollout status statefulset/todo-backend-db
	$(GKE_PROJECT_KUBECTL) rollout status deployment/todo-backend-dep
	$(GKE_PROJECT_KUBECTL) rollout status deployment/todo-app-dep
	$(GKE_PROJECT_KUBECTL) wait --for=condition=Programmed gateway/project-gateway --timeout=10m

# Workload identity federation: GitHub signs a token for each workflow run, and Google
# Cloud accepts it only from GITHUB_REPO. The same names are in .github/workflows/project.yaml.
GITHUB_REPO ?= flyokai/k8s-exercises
GITHUB_SA := github-actions-sa@$(GKE_PROJECT).iam.gserviceaccount.com
gke-github-setup:   ## once per project, after gke-setup: let GitHub Actions push images and deploy, without keys (3.6)
	$(GCLOUD) services enable iam.googleapis.com iamcredentials.googleapis.com sts.googleapis.com
	$(GCLOUD) iam service-accounts describe $(GITHUB_SA) >/dev/null 2>&1 || \
		$(GCLOUD) iam service-accounts create github-actions-sa --display-name "GitHub Actions SA"
	$(GCLOUD) iam workload-identity-pools describe github-pool --location global >/dev/null 2>&1 || \
		$(GCLOUD) iam workload-identity-pools create github-pool --location global --display-name "GitHub Actions Pool"
	$(GCLOUD) iam workload-identity-pools providers describe github-provider \
			--workload-identity-pool github-pool --location global >/dev/null 2>&1 || \
		$(GCLOUD) iam workload-identity-pools providers create-oidc github-provider \
			--workload-identity-pool github-pool --location global --display-name "GitHub provider" \
			--issuer-uri https://token.actions.githubusercontent.com \
			--attribute-mapping "google.subject=assertion.sub,attribute.repository=assertion.repository" \
			--attribute-condition "assertion.repository=='$(GITHUB_REPO)'"
	$(GCLOUD) artifacts repositories add-iam-policy-binding k8s-exercises --location $(GKE_REGION) \
		--member serviceAccount:$(GITHUB_SA) --role roles/artifactregistry.writer
	$(GCLOUD) projects add-iam-policy-binding $(GKE_PROJECT) --condition None \
		--member serviceAccount:$(GITHUB_SA) --role roles/container.developer
	number=$$($(GCLOUD) projects describe $(GKE_PROJECT) --format='value(projectNumber)') && \
		$(GCLOUD) iam service-accounts add-iam-policy-binding $(GITHUB_SA) --role roles/iam.workloadIdentityUser \
			--member "principalSet://iam.googleapis.com/projects/$$number/locations/global/workloadIdentityPools/github-pool/attribute.repository/$(GITHUB_REPO)"

gke-project-open:   ## print the project's URL and check that it answers
	@ip=$$($(GKE_PROJECT_KUBECTL) get gateway project-gateway -o jsonpath='{.status.addresses[0].value}'); \
	echo "http://$$ip/"; curl -sS --fail -m 10 -o /dev/null -w '%{http_code}\n' "http://$$ip/"

gke-project-delete: ## delete the namespace: the project, its load balancer, both disks and the Secret
	$(GKE_KUBECTL) delete namespace project --ignore-not-found
