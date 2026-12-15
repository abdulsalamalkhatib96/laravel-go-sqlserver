# Ownership and SQL semantics

Open validates, opens and pings one caller-owned pool. NewNamed prepares lazy pools and unwinds partial construction on failure. The Microsoft driver registers its standard driver names when imported. This library adds no global connections, initialization queries or package registries. Laravel registration is repeatable and borrows an existing manager. Close the app, then close the manager even when startup fails. Stop traffic first. Borrowed database handles become unusable after shutdown.

Query is read-only by convention. Consume all rows inside the callback, check scan errors and never retain rows. Exec and Query apply the shorter of the configured and caller deadlines. Direct database/sql methods bypass wrappers, including redaction. Neither callbacks nor application work can be preempted by a context unless they cooperate.

Transaction owns BeginTx, rollback on callback failure or panic, and commit. Pass sql.LevelReadCommitted or a server-supported isolation level. Use the supplied context and tx sequentially. Return the first error, close rows before another statement and never finish the transaction in the callback. One attempt is the default recommendation. Use 2–5 only for callbacks safe to replay after error 1205 with bounded jitter. No retry on commit errors. Keep external effects outside callbacks. Laravel transactions, savepoints, after-commit events and distributed commits are independent or unsupported. Inspect READ_COMMITTED_SNAPSHOT on the target database before reasoning about locks.

## T-SQL conventions

- Bind values with @p1 or sql.Named. Never rewrite question marks. Choose identifiers from reviewed constants, bracket each segment and double closing brackets. Never concatenate client identifiers.
- Prefer OUTPUT INSERTED into a table variable with triggers. Never rely on LastInsertId. Use stable ORDER BY with a unique tie-breaker for OFFSET/FETCH or keyset pagination.
- Bind decimal text with explicit DECIMAL precision and scale. Use NVARCHAR, BIT, BIGINT and COUNT_BIG for large counts. Treat rowversion as bytes. DATETIME2 has no timezone, so agree on UTC before encoding. Use DATETIMEOFFSET for offsets.
- No generated upserts, lock hints or bulk batching. For custom statements count every bound parameter, stay below 2,100 and respect the 1,000-row VALUES limit. Use one transaction if chunks must be atomic.
