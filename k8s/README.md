# Kubernetes manifests

These are starter manifests for the first deployment exercises, not a complete cluster setup.
Build images locally and make them available to your cluster before applying them.
For Kind, use `kind load docker-image IMAGE:TAG --name CLUSTER`.

Suggested order:
1. namespace.yaml
2. backend-config.yaml (replace demo values; use a Secret for passwords)
3. backend-deployment.yaml and backend-service.yaml
4. Add PostgreSQL/Redis resources as you reach the persistence assignments.
5. Add frontend resources after backend Service DNS works.

Do not use the development password in a real environment.
