TCG Lens Monorepo (Base Architecture)
=====================================

This repository is the foundation for the TCG Lens system: a polyglot monorepo that combines Go (Computer Vision), NestJS (APIs & Scrapers), and React Native (Mobile).

This initial base focuses on **architecture and layout only**. None of the technical tasks from `.cursor/rules/TECHNICAL_TASKS.mdc` are implemented yet.

Repository Layout
-----------------

- `apps/` – Deployable applications
  - `mobile/` – React Native (TypeScript) mobile client
  - `api-gateway/` – NestJS API gateway and user-facing logic
  - `vision-service/` – Go service for OpenCV image normalization and perceptual hashing
  - `price-scraper/` – NestJS worker for price scraping via VPN/proxies

- `libs/` – Shared internal libraries
  - `types/` – Shared TypeScript interfaces and Go structs
  - `proto/` – Protobuf definitions for internal/gRPC communication
  - `common-ui/` – Shared React/React Native UI components and styles

- `infra/` – Infrastructure as Code
  - `docker/` – Custom Dockerfiles (e.g., Go + OpenCV base image)
  - `k8s/` – Kubernetes manifests (for later scaling)

- `tools/` – Project tooling
  - `linters/` – Centralized linting configuration (ESLint, golangci-lint, etc.)

- Root config
  - `.bazelrc` – Global Bazel configuration
  - `WORKSPACE` – Bazel workspace and external rules (rules_go, rules_nodejs, etc.)
  - `docker-compose.yml` – Local orchestration (Postgres, Redis, VPN, and app services)
  - `.env.example` – Documented environment variables required by services

Conventions & Rules
-------------------

- **Bazel**
  - Every folder in the monorepo must have a `BUILD.bazel` file, even if it only contains placeholder targets for now.
  - Remote caching and full `rules_go` / `rules_nodejs` integration will be wired up as part of later infrastructure tasks.

- **Services**
  - Go services (e.g., `vision-service`) must avoid `panic` and wrap errors with contextual information.
  - NestJS services (`api-gateway`, `price-scraper`) should validate all external/mobile inputs and adopt resilient patterns like circuit breakers when talking to external APIs.

- **Definition of Done (future phases)**
  - Linting (`golangci-lint`, `eslint`) must pass for the modified services.
  - All required env vars must be documented in `.env.example`.
  - `docker-compose up` should bring up the required backing services (DB/Cache) and app containers.

Next Steps
----------

1. Configure Bazel `WORKSPACE` with `rules_go` and `rules_nodejs`, and define initial build targets in each `BUILD.bazel`.
2. Flesh out `docker-compose.yml` with concrete images and health checks for Postgres, Redis, VPN, and the app services.
3. Introduce shared types and proto definitions in `libs/`, then wire them into the apps.
4. Implement the technical tasks described in `.cursor/rules/TECHNICAL_TASKS.mdc` on top of this base architecture.

