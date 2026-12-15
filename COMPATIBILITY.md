# Compatibility and phase-zero findings

Target Go 1.27.5, Linux amd64. The independent core uses Microsoft go-mssqldb v1.12.0 (BSD-3-Clause). SQL Server 2022 Developer on Linux is the integration target. A target is not certification. See [local validation](docs/verification.md) and the CI run for the specific commit.

Inspected [Laravel Go v0.3.0](https://github.com/laravel/go-framework/tree/dd3169b0f6b76af4b5de96b4a7ca2f7c3ba928a8), module go.laravel.com, go 1.27. The tagged go.mod takes precedence over main. db/db.go defines Driver.Schemes, Open, Failure and Code. Open returns the framework Dialect enum. PostgreSQL, MySQL, MariaDB and SQLite are built in. db/dialect.go rewrites bindings internally, db/write.go selects mutation forms and db/schema_grammar.go dispatches DDL internally. No public custom compiler covers these paths. Returning a borrowed dialect would silently produce incorrect SQL.

| Surface at this pin | Scope | Evidence |
| --- | --- | --- |
| Package.Register, Registrar.Services, ServicesOf | experimental, separate example module | application round trip test |
| SQL authentication, encrypted pools, raw SQL, transactions | implemented | unit and engine jobs |
| Identity, trigger, decimal, Unicode, NULL, UUID, date/time, pagination, concurrency | explicit T-SQL examples only | engine suite, requires green run |
| Native model, relationships, schema, factories, seeds, Laravel transactions | unsupported | blocked on compiler hooks |
| Bulk, automatic upsert, nested transactions, replicas, Entra, Azure | unsupported | no claims |

## Proposed upstream change

Expose a per-connection compiler interface for bindings, identifier quoting, ordered pagination, mutation results and lock hints. Pair it with an optional schema compiler and metadata inspector. Reject missing capabilities before executing SQL. Retain current compilers as defaults and add a third-party dialect fixture proving a parameterized insert with OUTPUT and a paginated SELECT. Re-evaluate on each framework upgrade before enabling native integration.
