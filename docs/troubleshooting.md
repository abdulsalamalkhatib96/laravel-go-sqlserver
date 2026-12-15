# Troubleshooting

Use errors.Is for ErrConfig, ErrUnknown, ErrClosed, context cancellation and callback failures. Use errors.As with *sqlserver.Error for Kind, Number and OutcomeUnknown. The underlying Microsoft error may include sensitive values. Keep it out of responses and normal logs.

| Symptom | Action |
|---|---|
| ConnectionFailure | Check the TCP port, firewall, trusted CA and DNS certificate name. Never fall back to unencrypted transport. |
| Authentication (18456, 18452) | Check SQL login, permissions and access to the selected database. |
| Duplicate (2601, 2627) | Resolve the unique key conflict using business rules. |
| Constraint (547) | Check referenced rows and CHECK predicates. |
| Deadlock (1205) | Review lock order and indexes. Replay only a safe full transaction. |
| LockTimeout (1222) | Inspect blocking sessions. Abort the unit of work. |
| Timeout or Canceled | Check context deadlines and DB.Stats wait counters. Close rows and release pinned connections. |

An ambiguous write requires reconciliation against durable state before replay. OutcomeUnknown is a conservative warning for transport and commit failures. Its absence does not guarantee a multi-statement batch was atomic. Use explicit transactions and idempotency keys. Never issue a second write merely because the first request timed out.
