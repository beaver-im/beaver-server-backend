# Beaver Server Admin — Beaver IM Admin Service

[![License](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)
[![Version](https://img.shields.io/badge/version-3.0.4-blue.svg)](VERSION)
[![Go](https://img.shields.io/badge/go-1.26.8-blue.svg)](https://golang.org/)
[![Go-Zero](https://img.shields.io/badge/Go--Zero-v1.7.4-green.svg)](https://github.com/zeromicro/go-zero)
[![QQ Group](https://img.shields.io/badge/QQ-1013328597%2B-blue.svg)](https://qm.qq.com/q/82rbf7QBzO)

Go-Zero admin service (`admin_api`) powering the admin console (`beaver-manager`) with governance, moderation, release management, workbench, and cross-service observability queries.

Optional Value-Added Service: This repository is an independent, optional add-on under `beaver-server-package`. The core [beaver-server](https://github.com/beaver-im/beaver-server) is a self-contained IM closed loop—core IM works normally without deploying this service.

**Current version: [3.0.4](VERSION)** (see [`VERSION`](VERSION))

[English](README_EN.md) | [中文](README.md)

> For development and AI collaboration, read the [Chinese engineering handbook](docs/README.md) and [AGENTS.md](AGENTS.md). `.api` files under `app/admin/admin_api/api/` are the source of truth for HTTP contracts.

---

## Key Features

- **Admin Authentication**: Admin login and token endpoints (`auth_public`), with `JwtS2s` verification on protected groups
- **User & Social Governance**: Management and auditing for users, friends, groups, chats, circles, and moments
- **Moderation & Operations**: Content moderation, user feedback handling, system monitoring, and operational overview APIs
- **AI & Open Platform Admin**: Cross-service orchestration for `agent`, `digital`, `knowledge`, `knowledge_source`, and `open`
- **Assets, Releases & Logs**: Unified upload credentials, emoji packs, client release management, workbench, and OpenSearch log queries via `beaver-server-observability`

## Technology Stack

| Area | Technology | Notes |
|------|------------|-------|
| Language / Framework | Go 1.26.8 + Go-Zero v1.7.4 | Single-process HTTP admin service `admin_api` |
| Storage | MySQL 8.0 (GORM) + Redis 6.0 | Exclusive `beaver_admin` database and cache |
| Discovery & Auth | ETCD 3.5 + JWT / `JwtS2s` | Gateway ticket verification + east-west S2S machine tokens |
| Cross-Repo Calls | HTTP S2S (`remote/`) | Calls core `beaver-server` and AI / Open / Social / Doc / Observability |
| Deployment | Docker + Compose (plus K8s manifests) | Manifests and scripts under `deploy/docker/`, `deploy/k8s/`, `build/` |

## Architecture & Service Boundary

| Service | Port | Database | Route Prefix | Notes |
|---------|-----:|----------|--------------|-------|
| `admin_api` | 40000 | `beaver_admin` | `/beaver-backend/api/admin/<group>/v1/<action>` | `auth_public` is public; other registered groups require `JwtS2s` |

```text
beaver-manager (Admin Web)
  └──► gateway_api :20800 ──► admin_api :40000
                                 ├──► MySQL (beaver_admin) / Redis
                                 └──► remote/* (S2S HTTP) ──► beaver-server / ai / open / social / doc / observability
```

- **Single process, no RPC**: no `.proto` files or separate RPC server.
- **Strict DB boundary**: owns `beaver_admin` exclusively; cross-service data flows through `remote/` + `types/remote/` HTTP S2S APIs.
- **Gateway CORS**: CORS is handled centrally by `gateway_api`.

## Project Structure

```text
beaver-server-admin/
├── app/
│   ├── admin_api/         # Admin HTTP service (api/, etc/, internal/, admin.go)
│   └── admin_models/        # Exclusive models for beaver_admin
├── common/                    # Shared constants, identity, response, interceptors
├── commonconfig/              # Shared configuration and outbound registry
├── core/                      # MySQL / Redis / ETCD clients
├── database/                  # Migrations (RunMigrations)
├── middleware/                # HTTP middleware
├── remote/                    # Outbound S2S clients (server / ai / open / social / doc / observability)
├── types/                     # Outbound request/response DTOs
├── utils/                     # Logging (beaverlog), JWT, S2S helpers
├── template/                  # Custom goctl templates
├── deploy/                    # docker/ (compose kit) and k8s/ (manifests)
├── build/                     # Build and local start scripts
├── docs/                      # Engineering handbook (Chinese)
├── scripts/                   # Handbook validation scripts
└── main.go                    # Standalone DB initialization tool: go run main.go -db
```

## Quick Start

This repository is self-contained and builds without `beaver-server` alongside it:

```bash
git clone https://github.com/beaver-im/beaver-server-admin.git
cd beaver-server-admin
go mod tidy
```

### 1. Initialize Database

Ensure MySQL is running (see `main.go` for local DSN), then run:

```bash
go run main.go -db
```

### 2. Build & Test

```bash
go build ./...
go test ./...
```

### 3. Regenerate API Code

After editing `app/admin/admin_api/api/*.api`:

```bash
cd app/admin/admin_api
goctl api go -api admin_api.api -dir . --home ../../template
```

## Documentation & Resources

- [Engineering Handbook](docs/README.md) (Chinese)
- [Full Documentation](https://beaver-im.github.io/beaver-docs/)
- [Changelog](CHANGELOG.md) · [Security Policy](SECURITY.md)
- [QQ Group: 1013328597](https://qm.qq.com/q/82rbf7QBzO)

## Related Projects

| Group | Project | Repository | Description |
|-------|---------|------------|-------------|
| Main | beaver-server | [GitHub](https://github.com/beaver-im/beaver-server) | Core admin microservices |
| Clients | beaver-flutter | [GitHub](https://github.com/beaver-im/beaver-flutter) | Mobile client (Flutter) |
| | beaver-desktop | [GitHub](https://github.com/beaver-im/beaver-desktop) | Desktop client (Electron) |
| | beaver-web-manager | [GitHub](https://github.com/beaver-im/beaver-web-manager) | Admin web console |
| | beaver-web-oauth | [GitHub](https://github.com/beaver-im/beaver-web-oauth) | OAuth login portal |
| Server Subrepos | beaver-server-admin | [GitHub](https://github.com/beaver-im/beaver-server-admin) | Admin APIs (`admin_api`, this repo) |
| | beaver-server-ai | [GitHub](https://github.com/beaver-im/beaver-server-ai) | AI Agent service (Python) |
| | beaver-server-call | [GitHub](https://github.com/beaver-im/beaver-server-call) | Audio/video call service (LiveKit) |
| | beaver-server-observability | [GitHub](https://github.com/beaver-im/beaver-server-observability) | Logging & observability service |
| | beaver-server-online | [GitHub](https://github.com/beaver-im/beaver-server-online) | Online docs (HTTP + Yjs WS) |
| | beaver-server-open | [GitHub](https://github.com/beaver-im/beaver-server-open) | Open platform & bots |
| | beaver-server-social | [GitHub](https://github.com/beaver-im/beaver-server-social) | Circles & moments |

## Contributing

Issues and pull requests are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md).

## License & Legal Disclaimer

Licensed under the [Apache-2.0 License](LICENSE). See [LICENSE](LICENSE) and [LEGAL.md](LEGAL.md) for attribution and commercial licensing details.

Contact: [751135385@qq.com](mailto:751135385@qq.com)

## Star History

[![Star History Chart](https://api.star-history.com/svg?repos=beaver-im/beaver-server-admin&type=Date)](https://star-history.com/#beaver-im/beaver-server-admin&Date)
