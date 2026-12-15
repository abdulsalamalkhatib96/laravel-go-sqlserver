# Contributing

Use Go 1.27.5. Run these commands in the root and examples/laravel separately.

```sh
gofmt -l .
go mod verify
go mod tidy -diff
go vet ./...
go test -cover ./...
go test -race ./...
go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...
```

Run go test -fuzz=FuzzEnv -fuzztime=10s . at the root. For the real suite follow .github/workflows/ci.yml on an x86-64 Linux host with Docker after reviewing the SQL Server Developer EULA. Use only a disposable 127.0.0.1 tempdb instance. The job sets DISPOSABLE_SQLSERVER=yes, uses an ephemeral password and drops test objects. Apple Silicon emulation is unverified. Use Linux CI for engine checks.

Keep framework dependencies out of the root. Include a real engine regression for SQL changes and update the compatibility record. A release requires reviewed notes, explicit approval, passing service and platform jobs and a clean external consumer check.
