# TaskFlow — Kubernetes Learning Lab

A small full-stack task manager built with Go, PostgreSQL, Redis and Next.js.
The application is intentionally simple. The learning challenge is to deploy,
operate, troubleshoot and improve it with Kubernetes.

## Architecture

- `frontend/`: Next.js UI
- `backend/`: Go REST API
- PostgreSQL: durable task storage
- Redis: cache/optional dependency used for health reporting
- `compose.yaml`: local development environment
- `k8s/`: starter Kubernetes manifests (not a complete production setup)

## Requirements

- Docker Desktop (or Docker Engine + Compose)
- kubectl
- Kind or Minikube
- Optional: Helm, k9s, metrics-server

## Run locally with Docker Compose

```bash
docker compose up --build
```

Open:
- Frontend: http://localhost:3000
- API health: http://localhost:8080/health
- API readiness: http://localhost:8080/ready
- API tasks: http://localhost:8080/api/tasks

Stop:

```bash
docker compose down
```

Remove local database data too:

```bash
docker compose down -v
```

## API

- `GET /health` — process liveness; does not require dependencies
- `GET /ready` — checks PostgreSQL and Redis connectivity
- `GET /api/tasks` — list tasks
- `POST /api/tasks` — create `{ "title": "Learn Kubernetes" }`
- `PATCH /api/tasks/{id}` — update `{ "title": "...", "completed": true }`
- `DELETE /api/tasks/{id}` — delete a task

## Kubernetes learning rules

1. Do not start by applying every manifest.
2. First draw the architecture and explain which component needs to reach which other component.
3. Use `kubectl explain` and official documentation before asking an AI for a solution.
4. When something breaks, inspect events, logs, descriptions and endpoints before changing YAML.
5. Keep a short incident journal: symptom, evidence, root cause, fix, prevention.

## Assignments

### Level 0 — Understand the application (no Kubernetes yet)

**Problem:** You cannot operate an application whose dependencies and ports you do not understand.

Tasks:
- Start the stack with Compose.
- Create, complete and delete a task.
- Stop Redis and observe what happens to `/ready`.
- Stop PostgreSQL and observe the difference between `/health` and `/ready`.
- Inspect container logs and networks.

Hints:
- `docker compose ps`
- `docker compose logs -f backend`
- `docker inspect`
- Explain the difference between liveness and readiness in your own words.

Acceptance criteria:
- You can explain every service, port, environment variable and persistent volume.

### Level 1 — Your first cluster

**Problem:** The application runs in containers, but you need an orchestrator.

Tasks:
- Create a Kind or Minikube cluster.
- Inspect nodes and namespaces.
- Create a namespace named `taskflow`.
- Deploy only the backend first using a Deployment.
- Expose it internally with a ClusterIP Service.
- Use port-forward to call `/health`.

Hints:
- `kubectl get nodes`
- `kubectl create namespace taskflow`
- `kubectl apply -f ...`
- `kubectl get pods -n taskflow -o wide`
- `kubectl port-forward`

Acceptance criteria:
- Backend Pod is Running and API health is reachable through port-forward.

### Level 2 — Frontend and service discovery

**Problem:** Frontend and backend are separate workloads. How do they communicate without hardcoding Pod IPs?

Tasks:
- Deploy frontend.
- Create a backend Service.
- Configure the frontend API URL for the cluster environment.
- Expose frontend locally using port-forward.
- Delete a backend Pod and observe what replaces it.
  
Hints:
- Service DNS format: `<service>.<namespace>.svc.cluster.local`
- A Pod IP is temporary; a Service gives a stable virtual endpoint.
- Inspect Service selectors and EndpointSlices.

Acceptance criteria:
- Browser UI can create and list tasks through the in-cluster backend Service.

### Level 3 — Configuration and secrets

**Problem:** Environment-specific configuration should not be baked into images.

Tasks:
- Move non-sensitive settings into a ConfigMap.
- Put database credentials in a Secret.
- Reference both from the backend Deployment.
- Change a ConfigMap value and investigate whether existing Pods receive it.
- Roll out a new version when required.

Hints:
- `kubectl create configmap`
- `kubectl create secret generic`
- `envFrom`, `valueFrom`
- Secrets are base64-encoded, not automatically encrypted at rest. Do not commit real credentials.

Acceptance criteria:
- No database password is hardcoded in the Deployment image or source.

### Level 4 — Health probes and self-healing

**Problem:** A process can be alive while unable to serve traffic. A slow-starting app can also be killed too early.

Tasks:
- Add a liveness probe using `/health`.
- Add a readiness probe using `/ready`.
- Configure a startup probe.
- Intentionally break the readiness dependency and observe whether the Pod receives traffic.
- Configure sensible initial delays, periods and failure thresholds.

Hints:
- Liveness answers: should Kubernetes restart this container?
- Readiness answers: should this Pod receive traffic?
- Startup probes protect slow-starting applications.

Acceptance criteria:
- An unready backend is removed from Service endpoints; a liveness failure triggers restart.

### Level 5 — Requests, limits and scheduling

**Problem:** Without resource budgets, a workload can consume excessive node resources or be throttled unexpectedly.

Tasks:
- Set CPU and memory requests and limits for frontend and backend.
- Inspect actual resource use.
- Create a deliberately restrictive limit and observe the symptoms.
- Learn OOMKilled and CPU throttling.

Hints:
- `kubectl describe pod`
- `kubectl top pods` (requires metrics-server)
- Requests influence scheduling; limits constrain runtime consumption.

Acceptance criteria:
- You can explain requests vs limits and diagnose OOMKilled.

### Level 6 — Persistent data

**Problem:** Pods are disposable, but database data must survive Pod replacement.

Tasks:
- Deploy PostgreSQL with a StatefulSet and a PersistentVolumeClaim.
- Create a task.
- Delete the PostgreSQL Pod and verify the task remains.
- Inspect PVC/PV binding.
- Document backup and restore strategy.

Hints:
- StatefulSet, headless Service, PVC, StorageClass.
- A PVC is a request for storage; the cluster's provisioner supplies it.
- Never assume local-cluster storage behavior matches production.

Acceptance criteria:
- Data survives database Pod replacement.

### Level 7 — Ingress and external access

**Problem:** Port-forward is for debugging, not a normal user-facing entry point.

Tasks:
- Install an Ingress controller appropriate for your cluster.
- Create an Ingress rule for TaskFlow.
- Route browser traffic to frontend.
- Route `/api` traffic to backend, or use a frontend reverse proxy.
- Test DNS/hosts configuration and inspect controller logs.

Hints:
- Ingress resource alone does not implement routing; an Ingress controller is required.
- Understand host, path, pathType and backend Service.

Acceptance criteria:
- Reach the app through one stable local hostname.

### Level 8 — Scaling and rolling deployments

**Problem:** You need to scale under load and deploy updates without avoidable downtime.

Tasks:
- Scale backend replicas manually.
- Verify traffic reaches multiple Pods.
- Configure rolling update strategy.
- Deploy a changed image and observe rollout status.
- Roll back a bad deployment.
- Install metrics-server and create an HPA based on CPU.

Hints:
- `kubectl scale`
- `kubectl rollout status/history/undo`
- HPA needs resource requests and metrics.
- A single-node local cluster is only a learning environment.

Acceptance criteria:
- You can explain replica count, rollout strategy, readiness gates and HPA behavior.

### Level 9 — Security and operations

**Problem:** Workloads should have only the permissions and network access they need.

Tasks:
- Create a ServiceAccount for the application.
- Apply least-privilege RBAC (do not grant cluster-admin).
- Add NetworkPolicies where supported.
- Run containers as non-root where possible.
- Set read-only filesystem where practical.
- Add labels and resource quotas to the namespace.
- Practice troubleshooting `ImagePullBackOff`, `CrashLoopBackOff`, `Pending`, DNS failure and failed probes.

Hints:
- `kubectl auth can-i`
- NetworkPolicy enforcement depends on the CNI.
- Inspect `kubectl describe`, events, logs, endpoints and DNS separately.

Acceptance criteria:
- You can demonstrate least privilege and diagnose common failure states.

### Level 10 — Helm and production-style packaging

**Problem:** Copy-pasted YAML becomes difficult to maintain across environments.

Tasks:
- Convert your manifests into a Helm chart.
- Add `values.yaml` for local/dev settings.
- Install, upgrade and roll back releases.
- Separate application configuration from environment-specific values.
- Write an operations runbook.

Hints:
- Start with Deployments, Services, ConfigMaps, Secrets and Ingress templates.
- Keep secrets out of Git.
- Validate templates before installation.

Acceptance criteria:
- A fresh cluster can be deployed using documented Helm commands.

## Troubleshooting checklist

When a workload fails, work in this order:

```bash
kubectl get pods -n taskflow -o wide
kubectl describe pod <pod-name> -n taskflow
kubectl logs <pod-name> -n taskflow
kubectl logs <pod-name> -n taskflow --previous
kubectl get events -n taskflow --sort-by=.metadata.creationTimestamp
kubectl get svc,endpoints,endpointslices -n taskflow
kubectl get pvc -n taskflow
```

Do not randomly change YAML. State a hypothesis, gather evidence, then test one change.

## Suggested study rhythm

- Session 1: Levels 0–1
- Session 2: Level 2
- Session 3: Levels 3–4
- Session 4: Level 5
- Session 5: Level 6
- Session 6: Level 7
- Session 7: Level 8
- Session 8+: Levels 9–10 and incident drills

Move forward only when you can explain what you built and why.
