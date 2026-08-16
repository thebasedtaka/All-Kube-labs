# Kubernetes Learning Projects

This repository is a collection of hands-on Kubernetes labs and mini-projects covering infrastructure, deployment patterns, autoscaling, security, and containerized application workflows.

## Repository structure

### 1. autoscaling
Contains exercises and manifests for Kubernetes autoscaling concepts.

- `hpa-cpu/` — CPU-based Horizontal Pod Autoscaler examples
- `hpa-queue/` — queue-based autoscaling lab with Prometheus and custom metrics
- `starter/` — sample app and monitoring resources
- `utils/` — traffic generation helper scripts

### 2. colorapi-cluster
A small cluster-style project focused on a Go API and MongoDB deployment on Kubernetes.

- `color-api.yaml` / `color-svc.yaml` — application deployment and service manifests
- `mongodb-*.yaml` — MongoDB StatefulSet and service configuration
- `mongodb-init-*` — database initialization and credentials
- `go-api/` — Go API source and Dockerfile

### 3. google-kube
A more structured Kubernetes environment, organized by environment and shared config.

- `namespaces/` — namespace definitions
- `color-api/` — API deployment overlays for dev/prod
- `color-db/` — MongoDB manifests and overlays
- `shared-config/` — shared policies and networking configuration

### 4. kubernetes-security
Security-focused exercises and RBAC examples.

- `rbac/` — role bindings, cluster roles, and access control objects

### 5. run-container
A larger course-style repository of Kubernetes exercises and examples.

- `kubernetes-course/` — lessons, exercises, configs, and sample manifests for Docker/Kubernetes training

## Learning goals

This workspace demonstrates:

- Kubernetes object management and manifests
- Services, stateful workloads, and networking
- Horizontal Pod Autoscaling
- Monitoring and metrics integration
- RBAC and security fundamentals
- Deploying applications in dev/prod patterns
- Local cluster workflow and lab practice

## Suggested workflow

1. Start with the smaller labs in `autoscaling/` and `kubernetes-security/`.
2. Move to the application deployment patterns in `colorapi-cluster/` and `google-kube/`.
3. Use `run-container/` as a broader reference and practice set.
4. Apply manifest files with `kubectl` against a local cluster such as Minikube, Kind, or a managed Kubernetes environment.

## Notes

- This project is intended for learning and experimentation.
- Avoid committing secrets, credentials, or real production values.
- The repository includes sample YAML, labs, and exercise materials rather than a single production deployment.

## Recommended next steps before GitHub upload

- Review each directory for sensitive data or credentials.
- Add a license if you want to make it publicly reusable.
- Commit with a clear initial message, for example: `Initial Kubernetes learning repo`.
- Publish to GitHub and optionally add a project description and tags.
