# ![Laravel Go SQL Server • Encrypted connection pools](https://raw.githubusercontent.com/abdulsalamalkhatib96/abdulsalamalkhatib96/main/banners/sqlserver.png)

[![Tagged v1.0.0](https://img.shields.io/badge/tag-v1.0.0-096879?style=flat-square)](https://github.com/abdulsalamalkhatib96/laravel-go-sqlserver/tree/v1.0.0)
[![CI on main](https://github.com/abdulsalamalkhatib96/laravel-go-sqlserver/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/abdulsalamalkhatib96/laravel-go-sqlserver/actions/workflows/ci.yml)
[![License MIT](https://img.shields.io/badge/license-MIT-14324c?style=flat-square)](LICENSE)

[Example](#query-an-existing-table) · [All 14 packages](https://github.com/abdulsalamalkhatib96/abdulsalamalkhatib96/blob/main/PACKAGES.md) · [Releases](https://github.com/abdulsalamalkhatib96/laravel-go-sqlserver/releases) · [Issues](https://github.com/abdulsalamalkhatib96/laravel-go-sqlserver/issues)

| Tagged version | Go module | Laravel Go target | Status |
| --- | --- | --- | --- |
| [v1.0.0](https://github.com/abdulsalamalkhatib96/laravel-go-sqlserver/tree/v1.0.0) | 1.27.0+ | v0.3.0 example | Stable core · experimental adapter |

Encrypted Microsoft SQL Server pools for Go applications, with an independently importable Laravel Go service adapter. Uses Microsoft go-mssqldb and database/sql. **v1.0.0 core.** The application supplies T-SQL. Laravel's model builder, schema builder and transaction manager do not target these connections.

## Try it

Use Go 1.27.5 and an existing database. Inject SQLSERVER_URL through your environment or secret store using the format in [configuration](docs/configuration.md). The examples verify the server certificate by default.

```sh
git clone https://github.com/abdulsalamalkhatib96/laravel-go-sqlserver.git
cd laravel-go-sqlserver
go mod download
go run ./examples/basic
(cd examples/laravel && go run .)
```

The first program round-trips Arabic text. The second registers a manager using go.laravel.com v0.3.0, retrieves it from an application context and pings the database. Its local replace directive points to the checkout. Keep the example module separate from your core dependencies. For external builds, pin the reviewed commit with go get github.com/abdulsalamalkhatib96/laravel-go-sqlserver@v1.0.0.

## Query an existing table

Import the root module as sqlserver. Construct one manager at startup and close after draining requests. Use a request context for each operation.

```go
func note(ctx context.Context, m *sqlserver.Manager, id int64) (string, error) {
    var body string
    err := m.Query(ctx, "default",
        "SELECT body FROM dbo.notes WHERE id = @p1",
        func(rows *sql.Rows) error {
            if rows.Next() {
                return rows.Scan(&body)
            }
            if err := rows.Err(); err != nil {
                return err
            }
            return sql.ErrNoRows
        }, id)
    return body, err
}
```

Use Exec for writes without returned rows. For OUTPUT results borrow Connection and use QueryRowContext with your own deadline. Use a pinned connection for temporary tables. The [engine tests](integration/engine_test.go) show triggers, constraints, pagination, cancellation, pool limits and transaction replay.

## Operations

- [Architecture and transaction ownership](docs/architecture.md)
- [Configuration](docs/configuration.md) and [troubleshooting](docs/troubleshooting.md)
- [Compatibility and upstream proposal](COMPATIBILITY.md)
- [Verification and benchmarks](docs/verification.md)
- [Security](SECURITY.md) and [contributing](CONTRIBUTING.md)

For a disposable demo database only, APPLY_NOTES_MIGRATION=yes go run ./examples/migrate installs dbo.notes using the current connection. Use a separate deploy identity. The example takes a transaction-scoped application lock, checks the embedded script digest and records version 1. Re-running the same version is safe. Add new forward scripts for schema changes and prepare application-specific recovery before deployment. It never creates a database.

Before upgrading, review CHANGELOG.md and re-run the engine suite on an isolated instance. The framework adapter remains experimental.

## Configuration logging

Formatting a connection or provider configuration with `fmt` or encoding it as JSON now produces a redacted value. Use explicit application configuration fields for persistence. Never log individual credentials or URLs.

## Laravel Go module

Install `github.com/abdulsalamalkhatib96/laravel-go-sqlserver/laravel@<reviewed-commit>` as a separate module. Import it as `bridge`, register `bridge.Package{Manager: m}` in application packages, and resolve `bridge.From(req.Context())`. The application owns the manager and closes it after draining requests. Pool registration does not perform a connectivity check. Use `Manager.Ping` for readiness. The root module remains independent of the framework.
