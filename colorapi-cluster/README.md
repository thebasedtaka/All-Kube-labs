# ColorAPI Cluster

A compact lab project demonstrating a Go-based API deployed on Kubernetes with MongoDB as a StatefulSet. This repository contains the Kubernetes manifests and initialization scripts used to run the service locally (Minikube) or in a similar development cluster.

## Overview

This project shows how to:
- Build and containerize a Go HTTP API that exposes CRUD endpoints for a simple `color` resource.
- Run MongoDB as a `StatefulSet` with persistent storage and an init script for user creation.
- Deploy the API and database to a local Kubernetes cluster (Minikube).

## Contents

- `mongodb-ss.yaml` - StatefulSet manifest for MongoDB with a `volumeClaimTemplates` PVC.
- `mongodb-svc.yaml` - ClusterIP Service for MongoDB (headless for stable DNS).
- `mongodb-init-colordb.yaml` / `mongodb-init-colordb.sh` - ConfigMap and init scripts to create the application database and user.
- `mongodb-root-creds.yaml`, `mongodb-colordb-credentials.yaml` - Secrets for MongoDB users.
- Go API source (not included here) or container image should be referenced in a Deployment manifest.
- `test.sh` - convenience script for quick checks (exists in workspace).

## Quick start (Minikube)

1. Start Minikube and set context:

```bash
minikube start
kubectl config use-context minikube
```

2. Apply the manifests in this folder:

```bash
kubectl apply -f .
```

3. Check resources:

```bash
kubectl get statefulsets,svc,pods
```

4. To access the API (if exposed as a NodePort):

```bash
minikube service <api-service-name> --url
```

## Key details

- Use `StatefulSet` for MongoDB to provide stable network IDs and persistent volumes.
- The init script mounts via a `ConfigMap` to `/docker-entrypoint-initdb.d` so MongoDB initializes the database user only when needed.
- Secrets are injected into the MongoDB container as environment variables via `secretKeyRef`.
- The API reads connection info from environment variables (for example, `MONGODB_URI` and `DATABASE_NAME`).

## Troubleshooting

- If `kubectl apply` fails with `no matches for kind "StatefulSet" in version "v1"`, ensure the manifest uses `apiVersion: apps/v1`.
- If a `StatefulSet` error mentions `spec.template.volumes`, verify `volumes:` is indented under `spec.template.spec`.
- Inspect logs with `kubectl logs <pod> -c <container>` and describe resources with `kubectl describe pod <pod>`.

## Testing

- Test endpoints with `curl` or Postman. Example for health check:

```bash
curl $(minikube service --url <api-service-name>)/health
```

- Use `kubectl port-forward` for direct access to a Pod or Service when needed.

## Next steps and improvements

- Add an `Ingress` for streamlined external access.
- Package manifests with Helm for templating and environment-specific values.
- Add CI/CD (GitHub Actions) to build, test, and publish images.
- Consider running MongoDB as a replica set for production-like testing.

## License

Choose and add an appropriate license file (e.g., MIT). If this will be public, avoid committing real secrets.
# K8-Color-API
