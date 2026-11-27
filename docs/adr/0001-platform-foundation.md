# ADR 0001 — Platform Foundation

## Status
Accepted upon completion of Module 01, subject to successful local verification.

## Context
Sisdeve - Agro requires a reliable HTTP and persistence foundation that can evolve incrementally through business modules, with automated tests and environment-independent configuration.

## Decision
- Use Go 1.27.4 with module path `github.com/devjuniorhanun/sisdeve-agro-go`, the application entry point in `cmd/api`, and shared technical components in `internal/platform`.
- Use the standard library's `net/http` and `ServeMux` for HTTP transport, with explicit timeouts and graceful shutdown.
- Standardize JSON responses and errors; implement access logging and panic recovery middleware using `log/slog`, without logging credentials.
- Configure the application through environment variables. Exclude the local `.env` from version control and track `.env.example`.
- Run PostgreSQL 18 Alpine through Docker Compose for local development, mounting persistent storage at `/var/lib/postgresql` and publishing the database port on the loopback interface. Separate the application account from the administrative account.
- Use `pgxpool` for connection pooling. `GET /health` checks process liveness; `GET /ready` checks database connectivity.
- Manage explicit, sequentially numbered SQL migrations through the Goose CLI. Use the `agro` schema for business tables and retain the migration history in the `public` schema.
- Use TDD for Go behavior, REST Client for HTTP verification, and Makefile targets for execution, checks, and migrations.

## Alternatives Considered
- External HTTP framework: deferred in favor of the standard library.
- Automatic migrations during API startup: rejected to decouple structural database changes from service execution.
- PostgreSQL installed directly on the host: replaced with a container to improve reproducibility of the local development environment.

## Consequences
- The application requires PostgreSQL to be reachable during startup. At runtime, `/ready` reports database unavailability.
- Operators must apply migrations before starting a version that depends on them. Readiness does not verify migration versions.
- Development settings do not replace production policies. TLS, least-privilege access, backups, and secrets management must be configured for deployment.
- Material architectural changes will be documented in subsequent ADRs at module completion, preserving the decision history.
