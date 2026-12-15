//go:build integration

package integration

import (
	"context"
	"database/sql"
	"errors"
	s "github.com/abdulsalamalkhatib96/laravel-go-sqlserver"
	mssql "github.com/microsoft/go-mssqldb"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func check(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(s.Classify(err, false))
	}
}
func kind(t *testing.T, err error, want s.Kind) {
	t.Helper()
	var e *s.Error
	if !errors.As(err, &e) || e.Kind != want {
		t.Fatalf("expected %s, got %v", want, s.Classify(err, false))
	}
}
func open(t testing.TB) (*s.Manager, *sql.DB) {
	t.Helper()
	c, err := s.FromEnv()
	check(t, err)
	if c.Database != "tempdb" || c.Host != "127.0.0.1" || os.Getenv("DISPOSABLE_SQLSERVER") != "yes" {
		t.Fatal("requires disposable loopback tempdb")
	}
	m, err := s.NewManager(c)
	check(t, err)
	t.Cleanup(func() { m.Close() })
	check(t, m.Ping(t.Context()))
	db, err := m.Connection("default")
	check(t, err)
	return m, db
}

func TestEngine(t *testing.T) {
	m, db := open(t)
	ctx := t.Context()
	c, _ := s.FromEnv()
	c.UnsafeTrustServerCertificate = false
	if bad, err := s.Open(ctx, c); err == nil {
		bad.Close()
		t.Fatal("self-signed certificate accepted")
	}
	c.UnsafeTrustServerCertificate = true
	c.Password += "x"
	_, err := s.Open(ctx, c)
	kind(t, err, s.Authentication)
	var encryption string
	check(t, db.QueryRowContext(ctx, "SELECT encrypt_option FROM sys.dm_exec_connections WHERE session_id=@@SPID").Scan(&encryption))
	if encryption != "TRUE" {
		t.Fatal("unencrypted")
	}
	exec := func(q string, args ...any) { t.Helper(); _, err := m.Exec(ctx, "default", q, args...); check(t, err) }
	exec("CREATE TABLE dbo.[go]]items] (id bigint IDENTITY PRIMARY KEY, label nvarchar(80) UNIQUE, amount decimal(18,4), uid uniqueidentifier DEFAULT NEWID(), dt datetime2(7), opt int NULL, total AS amount+1, rv rowversion)")
	defer db.ExecContext(context.Background(), "DROP TABLE dbo.[go]]items]")
	exec("CREATE TRIGGER dbo.go_audit ON dbo.[go]]items] AFTER INSERT AS BEGIN SET NOCOUNT ON; END")
	const insert = "DECLARE @ids TABLE(id bigint); INSERT dbo.[go]]items](label,amount,dt) OUTPUT inserted.id INTO @ids VALUES(@p1,CAST(@p2 AS decimal(18,4)),CONVERT(datetime2(7),'2026-10-01T12:34:56.1234567')); SELECT id FROM @ids"
	var id int64
	check(t, db.QueryRowContext(ctx, insert, "مرحبا ?", "12.3400").Scan(&id))
	if id != 1 {
		t.Fatal("identity")
	}
	check(t, m.Query(ctx, "default", "SELECT label,CONVERT(varchar(32),amount),uid,dt,opt,rv FROM dbo.[go]]items] WHERE id=@p1 AND '?'='?' /* ? */", func(r *sql.Rows) error {
		if !r.Next() {
			return sql.ErrNoRows
		}
		var label, amount string
		var uid mssql.UniqueIdentifier
		var dt time.Time
		var opt sql.NullInt64
		var rv []byte
		if err := r.Scan(&label, &amount, &uid, &dt, &opt, &rv); err != nil {
			return err
		}
		if label != "مرحبا ?" || amount != "12.3400" || uid == (mssql.UniqueIdentifier{}) || dt.Nanosecond() != 123456700 || opt.Valid || len(rv) != 8 {
			t.Fatal("value mismatch")
		}
		return nil
	}, id))
	_, err = m.Exec(ctx, "default", "INSERT dbo.[go]]items](label) VALUES(@p1)", "مرحبا ?")
	kind(t, err, s.Duplicate)
	if _, err = m.Exec(ctx, "default", "UPDATE dbo.[go]]items] SET amount=1e20"); err == nil {
		t.Fatal("overflow")
	}
	marker := errors.New("abort")
	err = m.Transaction(ctx, "default", sql.LevelReadCommitted, 1, func(ctx context.Context, tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "DELETE FROM dbo.[go]]items]"); err != nil {
			return err
		}
		return marker
	})
	if !errors.Is(err, marker) {
		t.Fatal("rollback failed")
	}
	exec("INSERT dbo.[go]]items](label,amount) VALUES(N'b',12.3400)")
	var next string
	check(t, db.QueryRowContext(ctx, "SELECT label FROM dbo.[go]]items] ORDER BY amount,id OFFSET 1 ROWS FETCH NEXT 1 ROWS ONLY").Scan(&next))
	if next != "b" {
		t.Fatal("pagination or rollback")
	}
	exec("UPDATE dbo.[go]]items] SET opt=1 WHERE label=N'b'")
	exec("DELETE dbo.[go]]items] WHERE opt=1")
	conn, err := db.Conn(ctx)
	check(t, err)
	defer conn.Close()
	_, err = conn.ExecContext(ctx, "CREATE TABLE #local (i int); INSERT #local VALUES(9)")
	check(t, err)
	var i int
	check(t, conn.QueryRowContext(ctx, "SELECT i FROM #local").Scan(&i))
	if i != 9 {
		t.Fatal("temp table")
	}
	short, cancel := context.WithTimeout(ctx, 150*time.Millisecond)
	defer cancel()
	_, err = m.Exec(short, "default", "WAITFOR DELAY '00:00:05'")
	if err == nil || short.Err() == nil {
		t.Fatal("deadline ignored")
	}
	db.SetMaxOpenConns(1)
	wait, stop := context.WithTimeout(ctx, 100*time.Millisecond)
	defer stop()
	if !errors.Is(m.Ping(wait), context.DeadlineExceeded) {
		t.Fatal("pool deadline")
	}
}

func TestLocks(t *testing.T) {
	m, db := open(t)
	ctx, cancel := context.WithTimeout(t.Context(), 25*time.Second)
	defer cancel()
	_, err := db.ExecContext(ctx, "CREATE TABLE dbo.go_lock(id int PRIMARY KEY, n int CONSTRAINT DF_go_n DEFAULT 0); INSERT dbo.go_lock(id) VALUES (1),(2)")
	check(t, err)
	defer db.ExecContext(context.Background(), "DROP TABLE dbo.go_lock")
	_, err = db.ExecContext(ctx, "CREATE TABLE dbo.go_child(id int REFERENCES dbo.go_lock(id))")
	check(t, err)
	defer db.ExecContext(context.Background(), "DROP TABLE dbo.go_child")
	_, err = m.Exec(ctx, "default", "INSERT dbo.go_child VALUES(3)")
	kind(t, err, s.Constraint)
	const update = "UPDATE dbo.go_lock WITH (ROWLOCK) SET n=n+1 WHERE id=@p1"
	tx, err := db.BeginTx(ctx, nil)
	check(t, err)
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, update, 1)
	check(t, err)
	_, err = m.Exec(ctx, "default", "SET LOCK_TIMEOUT 120; "+update, 1)
	kind(t, err, s.LockTimeout)
	check(t, tx.Rollback())
	for attempts := 1; attempts <= 2; attempts++ {
		var entered atomic.Int32
		ready := make(chan struct{})
		results := make(chan error, 2)
		var wg sync.WaitGroup
		for i := 1; i <= 2; i++ {
			wg.Go(func() {
				results <- m.Transaction(ctx, "default", sql.LevelReadCommitted, attempts, func(ctx context.Context, tx *sql.Tx) error {
					if _, err := tx.ExecContext(ctx, "SET LOCK_TIMEOUT -1; "+update, i); err != nil {
						return err
					}
					if entered.Add(1) == 2 {
						close(ready)
					}
					select {
					case <-ctx.Done():
						return ctx.Err()
					case <-ready:
					}
					_, err := tx.ExecContext(ctx, update, 3-i)
					return err
				})
			})
		}
		wg.Wait()
		a, b := <-results, <-results
		if a == nil {
			a, b = b, a
		}
		check(t, b)
		if attempts == 1 {
			kind(t, a, s.Deadlock)
		} else {
			check(t, a)
			if entered.Load() != 3 {
				t.Fatal("expected one full replay")
			}
			var sum int
			check(t, db.QueryRowContext(ctx, "SELECT SUM(n) FROM dbo.go_lock").Scan(&sum))
			if sum != 6 {
				t.Fatal("unexpected committed increments")
			}
		}
	}
	var col string
	check(t, db.QueryRowContext(ctx, "SELECT name FROM sys.default_constraints WHERE parent_object_id=OBJECT_ID('dbo.go_lock')").Scan(&col))
	if col != "DF_go_n" {
		t.Fatal("default metadata")
	}
	_, err = db.ExecContext(ctx, "ALTER TABLE dbo.go_lock DROP CONSTRAINT ["+strings.ReplaceAll(col, "]", "]]")+"]")
	check(t, err)
}
func BenchmarkRead(b *testing.B) {
	m, db := open(b)
	ctx := b.Context()
	scan := func(r *sql.Rows) error {
		if !r.Next() {
			return sql.ErrNoRows
		}
		var i int
		return r.Scan(&i)
	}
	b.Run("native", func(b *testing.B) {
		for b.Loop() {
			r, err := db.QueryContext(ctx, "SELECT 1")
			check(b, err)
			check(b, scan(r))
			check(b, r.Close())
		}
	})
	b.Run("managed", func(b *testing.B) {
		for b.Loop() {
			check(b, m.Query(ctx, "default", "SELECT 1", scan))
		}
	})
}
