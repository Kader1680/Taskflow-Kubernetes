# Prompt for Claude Code

You are a senior full-stack engineer. Build and maintain the TaskFlow application in this repository as a small, reliable Kubernetes learning lab.

## Goal
Deliver a working full-stack task manager with:
- Go REST API
- Next.js frontend
- PostgreSQL for durable task data
- Redis as a runtime dependency / health-checked service
- Dockerfiles for frontend and backend
- Docker Compose for the complete local stack
- A detailed README containing staged Kubernetes assignments from beginner to advanced

## Functional requirements
- List, create, update (title/completed), and delete tasks.
- Use PostgreSQL; create the schema safely on startup for this learning project.
- Expose `/health` as a liveness endpoint that checks only the process.
- Expose `/ready` as a readiness endpoint that checks PostgreSQL and Redis.
- Configure dependencies using environment variables.
- Return appropriate HTTP status codes and JSON.
- Frontend must call the backend using a configurable API base URL.
- Include loading, empty and error states.

## Engineering requirements
- Keep the code small and readable; avoid unnecessary abstractions and microservices.
- Use multi-stage Docker builds and non-root runtime users where practical.
- Add graceful shutdown, request timeouts, input validation and useful logs.
- Add tests for API behavior and document how to run them.
- Ensure Docker Compose starts PostgreSQL, Redis, backend and frontend with health checks and persistent PostgreSQL storage.
- Do not put real credentials in source control.
- Pin sensible dependency versions.
- Verify the project by running tests and building the containers where tooling permits. Never claim a check passed unless you ran it.

## Kubernetes learning requirements
The README must contain assignments, not just a Kubernetes tutorial. For every assignment include:
1. The operational problem / scenario.
2. The task and expected outcome.
3. A small number of hints (commands or concepts), not the complete solution.
4. Acceptance criteria.
5. A troubleshooting challenge or failure injection where safe.

Progress from:
- cluster, namespace, Pods, Deployments, Services, labels/selectors
- ConfigMaps and Secrets
- liveness, readiness and startup probes
- resource requests/limits
- PostgreSQL StatefulSet, PVC and persistence
- Ingress and service discovery
- rolling updates, rollback, scaling and HPA
- RBAC, ServiceAccounts, NetworkPolicies and security contexts
- Helm packaging and troubleshooting common Pod states

Keep the focus on Kubernetes. Do not add Kafka, gRPC, microservices, service mesh or cloud-provider-specific services. The application is intentionally one Go API plus one Next.js frontend.

## Workflow
First inspect the existing repository. Preserve working files where possible. Implement missing pieces, run tests/builds, fix errors, then update README with exact commands for this repo. At the end, summarize architecture, files changed, commands actually verified, and any remaining manual steps.
