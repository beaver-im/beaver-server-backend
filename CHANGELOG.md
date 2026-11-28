# 📝 Changelog

All notable changes to **beaver-server-backend** will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Complete open-source documentation (`README.md`, `README_EN.md`, `LICENSE`, `LEGAL.md`, `CONTRIBUTING.md`, `SECURITY.md`, `CHANGELOG.md`)

## [3.0.4] - 2026-11-28

### Changed
- Aligned service version to `3.0.4` and documented optional value-added service boundary

## [3.0.1] - 2026-11-26

### Added
- Standalone go-zero admin service `backend_admin` (`:40000`) with exclusive `beaver_backend` MySQL schema
- S2S integration with `beaver-server` and standalone service repositories (`remote/server`, `remote/ai`, `remote/open`, `remote/social`, `remote/doc`, `remote/observability`)
- Unified file upload credential flow and observability log query integration
