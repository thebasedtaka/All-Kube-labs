# Kubernetes Lab Repository

This repository is my personal Kubernetes lab and learning workspace. It contains hands-on exercises, manifest examples, and small deployment projects I built while practicing Kubernetes concepts such as workloads, services, autoscaling, security, and cluster configuration.

## Purpose

This repo is meant to document my learning progress and serve as a reference for future Kubernetes work. It includes both small focused labs and more complete example setups for deployment patterns.

## Repository structure

### 1. autoscaling
My practice area for Kubernetes autoscaling.

- `hpa-cpu/` — CPU-based Horizontal Pod Autoscaler examples
- `hpa-queue/` — queue-based scaling experiments with metrics and monitoring
- `starter/` — sample workloads and supporting configs
- `utils/` — helper scripts for generating traffic

### 2. colorapi-cluster
A small app deployment lab featuring a Go API and MongoDB on Kubernetes.

- `color-api.yaml` / `color-svc.yaml` — API deployment and service
- `mongodb-*.yaml` — MongoDB StatefulSet and service setup
- `mongodb-init-*` — database initialization and secret configuration
- `go-api/` — Go service source and container build files

### 3. google-kube
A multi-environment Kubernetes setup used for practicing deployment organization and environment-specific overlays.

- `namespaces/` — namespace definitions
- `color-api/` — application manifests for dev and prod
- `color-db/` — database manifests and config
- `shared-config/` — reusable policy and networking configuration

### 4. kubernetes-security
My RBAC and security lab work.

- `rbac/` — roles, role bindings, and cluster role examples

### 5. run-container
A broader reference set of Docker and Kubernetes exercises, configs, and practice materials.

- `kubernetes-course/` — labs and examples used during study and practice

## What I am practicing here

- Kubernetes object management and YAML manifests
- Deployment, service, and StatefulSet patterns
- Autoscaling with HPA and metrics-based scaling
- Monitoring and observability basics
- RBAC and access control
- Multi-environment deployment structure
- Local Kubernetes workflows using Minikube or similar tools

## Workflow

1. Explore the smaller lab folders first.
2. Apply the manifests to a local cluster for hands-on testing.
3. Use the app and database examples to understand service connectivity and persistence.
4. Extend the labs with my own experiments and adjustments.

## Notes

- This repository is for learning, experimentation, and personal reference.
- Secrets and credentials should never be committed to GitHub.
- Some folders are intentionally instructional and may contain example resources rather than production-ready setups.

## Next steps

- Review all manifests for sensitive data before publishing.
- Add a license if I want to make the repo publicly reusable.
- Push the repo to GitHub and use a clear project description.
