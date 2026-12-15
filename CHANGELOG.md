# Changelog

## v1.0.0

The v1 root API covers encrypted SQL Server pools, bounded queries, classified errors and explicit transaction replay for confirmed deadlocks. Manager registration does not replace a readiness ping. Configuration JSON is redacted. Never retry a write with an unknown outcome. The framework adapter is a separate module available by commit. This version does not implement Laravel ORM or schema grammar.

- Added SQL authentication, mandatory encryption, named pools, startup checks, bounded calls and redacted errors.
- Added explicit transaction ownership with optional deadlock replay.
- Added experimental Laravel Go v0.3.0 service sample, basic Go sample and forward-only migration example.
- Added SQL Server 2022 tests and CI. No native Laravel query grammar or schema integration.
