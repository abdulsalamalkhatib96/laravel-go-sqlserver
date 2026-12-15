# Verification record · 2026-12-15

Linux amd64, Debian 13, AMD EPYC 9V74, Go 1.27.5. Microsoft SQL Server 2022 Developer 16.0.4335.5 ran as a local process from Microsoft's SHA-256 checked package on loopback. This is a development validation, not a supported deployment topology. Container CI and macOS are separate checks.

The clean Laravel v0.3.0 bootstrap compiled and ran before integration. Both modules passed go mod verify, go mod tidy -diff, go vet ./..., go test ./..., go test -race ./... and govulncheck v1.11.0. The root package measured 76.6% statement coverage in unit tests. A five-second FuzzEnv run with two workers passed 61,665 executions.

The basic and Laravel examples connected. The notes migration ran twice. The disposable database used encryption with an explicit self-signed development override. The test first rejected that certificate with verification enabled. A successful connection with a CA-issued production certificate remains unverified.

```sh
go test -tags integration -race -count=1 -timeout=100s -v ./integration
go test -tags integration -run '^$' -bench BenchmarkRead -benchmem ./integration
```

TestEngine and TestLocks passed, including invalid login, Unicode, decimal overflow, trigger identity, UUID, datetime precision, rowversion, NULL, ordering ties, rollback, connection-local temp tables, cancellation, exhausted pools, FK and unique errors, lock timeout, deadlock victim classification, complete replay and committed counts.

| Loopback SELECT 1 | ns/op | B/op | allocs/op |
|---|---:|---:|---:|
| database/sql | 200343 | 2675 | 44 |
| Manager.Query | 221000 | 3334 | 52 |

One run with nine logical processors available to Go. Managed calls include a timeout and cleanup. This is a smoke benchmark, not a throughput forecast. No bulk benchmark or Azure certification.
