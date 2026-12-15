# Configuration

FromEnv reads SQLSERVER_URL in the form `sqlserver://USER:PASSWORD@HOST:1433?database=NAME`. Percent-encode URL components, especially @, /, ? and # in user information. Only the database parameter is accepted. Use TCP SQL authentication. Integrated authentication, named instance discovery and token authentication are outside scope.

| SQLSERVER_ suffix | Default | Meaning |
|---|---|---|
| CONNECT_TIMEOUT | 10s | connect dial and ping budget |
| QUERY_TIMEOUT | 30s | total managed call budget including retries |
| MAX_OPEN | 10 | maximum open connections per pool |
| MAX_IDLE | 2 capped at MAX_OPEN | idle pool capacity |
| MAX_LIFETIME | 30m | connection lifetime |
| APP_NAME | laravel-go-sqlserver | login application name |
| READ_ONLY_INTENT | false | routing request only, never access control |
| UNSAFE_TRUST_SERVER_CERTIFICATE | false | development only, bypasses identity verification |

Durations use Go syntax. Zero numeric pool settings select defaults. In production install a trusted CA, use a DNS name on the certificate and leave the unsafe override disabled. TLS 1.2 minimum, encryption required. Never serialize Config, environment variables or unwrapped errors to logs.

NewManager(cfg) creates the default pool. NewNamed(map[string]Config{"primary": primary, "reports": reports}) uses exactly those names. Ping checks all pools sequentially and stops at the first failure. Bound aggregate startup time with a parent context. Named pools share no transaction or automatic routing. Account for pool capacity across all processes.
