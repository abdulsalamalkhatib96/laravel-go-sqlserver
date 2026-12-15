# v1.0.0 · SQL Server connection management

The v1 root API covers encrypted SQL Server pools, bounded queries, classified errors and explicit transaction replay for confirmed deadlocks. Manager registration does not replace a readiness ping. Configuration JSON is redacted. Never retry a write with an unknown outcome. The framework adapter is a separate module available by commit. This version does not implement Laravel ORM or schema grammar.

Install with `go get github.com/abdulsalamalkhatib96/laravel-go-sqlserver@v1.0.0` using a patched Go 1.27.5 or newer compatible toolchain. If upgrading from a pseudo-version, review go.mod and rerun the application tests. The stable contract covers the documented core. The Laravel Go v0.3.0 integration remains experimental while upstream is pre-1.0. This is not an independent security certification.

MIT applies to repository code. Third-party dependencies retain their own licenses.
