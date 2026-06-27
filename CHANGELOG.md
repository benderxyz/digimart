# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- gRPC API for products service (GetProduct, ListProducts, CreateProduct, UpdateProduct, DeleteProduct)
- Apache Kafka integration for event streaming
- Grafana dashboard for monitoring (HTTP metrics, order stats, webhook delivery, cache hit rate)
- GitLab CI/CD pipeline with multi-stage build and deployment
- Integration tests for Product API
- Jitter to webhook backoff to prevent thundering herd problem

### Changed
- Updated README with current project state and architecture details
- Added Kafka and gRPC configuration to .env.example

### Fixed
- Webhook backoff now includes ±25% jitter to avoid synchronized retries

## [1.0.0] - 2026-06-27

### Added
- Initial project structure with clean architecture
- PostgreSQL repositories for products, orders, and webhooks
- Redis caching for product catalog with invalidation
- REST API endpoints for products and orders
- Event-driven architecture with pub/sub pattern
- Worker pool for async event processing
- Circuit breaker pattern for external service calls
- Webhook delivery with exponential backoff (1s to 10min, max 10 attempts)
- Idempotency keys for order processing
- Prometheus metrics collection
- Health check endpoints (liveness and readiness probes)
- Multi-stage Docker build for production
- Kubernetes manifests with HPA autoscaling
- Makefile with development commands
- Unit tests with race detection and coverage

[Unreleased]: https://github.com/benderxyz/digimart/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/benderxyz/digimart/releases/tag/v1.0.0
