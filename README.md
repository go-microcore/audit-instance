# Microcore Audit Instance

[![Build](https://github.com/go-microcore/audit-instance/actions/workflows/release.yaml/badge.svg)](https://github.com/go-microcore/audit-instance/actions/workflows/release.yaml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Docker Pulls](https://img.shields.io/docker/pulls/microcorelab/audit-instance.svg)](https://hub.docker.com/r/microcorelab/audit-instance)

> **⚠️ Release Candidate — Not Production Ready**
>
> This project is currently in Release Candidate (RC) status and is not yet recommended for production use. The core architecture and public APIs are established, but the project is still undergoing production hardening, including further testing, operational validation, and refinement of edge cases. The current release is intended for evaluation, development, experimentation, and early adoption. Production readiness is planned for a future stable release.

Audit Instance is the accountability layer for the Microcore platform: it captures, stores, and provides traceability for security-sensitive and business-critical operations across services. It records who performed an action, what resource was affected, what the result was, and how the operation relates to the distributed trace. It is not just a logging service; it is a dedicated audit trail designed for reliable historical records, operational investigation, and security accountability. Audit records are collected asynchronously through the platform messaging infrastructure, allowing business services to remain independent from audit storage and processing. It is built for systems that need to answer not only what happened, but who did it, what was affected, when it happened, and how the operation can be traced across the system.

## Features

- Centralized collection and storage of operations
- Capture actors, actions, results, and execution context
- Structured audit records
- Link audit records to traces and spans
- Independently scale audit processing and storage
- Search and filter operation history
- Analyze activity by services, resources, actors, and results
- Provide a unified audit layer for all Microcore services
- Support security-sensitive and business-critical operations

## Documentation
[https://microcore.dev/services/audit/instance](https://microcore.dev/services/audit/instance)

## License

This project is licensed under the terms of the [MIT License](LICENSE).

Copyright © 2026 Microcore
