# Changelog

All notable changes are recorded here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

## [0.2.0] - 2026-12-17

### Changed

- **Breaking:** Upgraded minimum dependencies to `go.laravel.com v0.4.0`, `github.com/bowerbird-si/goblade v0.9.0`, and `github.com/bowerbird-si/laravel-go-format v0.3.0`.
- Updated the package kit pin to `kit-v0.3.29`.

### Migration

- **Upgrading from `v0.1.x`:** Upgrade your application to `go.laravel.com v0.4.0` and `github.com/bowerbird-si/goblade v0.9.0` before bumping to `goblade-cache v0.2.0`. Public Go APIs are unchanged. Applications staying on `go.laravel.com v0.3.0` can continue on `v0.1.x`, which receives security fixes until 17 Mar 2027.

## [0.1.0] - 2026-12-14

### Added

- Lazy `@cache` and `@endcache` directives for GoBlade HTML views.
- Standalone memory storage and a Laravel for Go adapter for the application's default cache.
- Key namespaces, expiring chunks, byte limits, and error classification.
- Replay tests for 88 PHP fixtures with explicit Go and PHP expectations for divergences.
