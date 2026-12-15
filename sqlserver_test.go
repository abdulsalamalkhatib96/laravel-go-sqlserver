package sqlserver

import (
	"context"
	"crypto/tls"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	mssql "github.com/microsoft/go-mssqldb"
)

func config() Config {
	return Config{Host: "db.example", Database: "demo", User: "app", Password: "p@ss;?"}
}
func TestConnector(t *testing.T) {
	for _, unsafe := range []bool{false, true} {
		c := config()
		c.UnsafeTrustServerCertificate = unsafe
		c.ReadOnlyIntent = true
		c, err := c.normalize()
		if err != nil {
			t.Fatal(err)
		}
		p, err := c.params()
		if err != nil {
			t.Fatal(err)
		}
		if p.TLSConfig.InsecureSkipVerify != unsafe || p.TLSConfig.ServerName != c.Host || p.TLSConfig.MinVersion < tls.VersionTLS12 || p.Password != c.Password || p.Port != 1433 || !p.ReadOnlyIntent || p.Host != c.Host || len(p.Protocols) == 0 {
			t.Fatal("unexpected connection parameters")
		}
		if strings.Contains(fmt.Sprintf("%v %+v %#v", c, c, c), c.Password) {
			t.Fatal("credential exposed")
		}
	}
}
func TestEnv(t *testing.T) {
	t.Setenv("SQLSERVER_URL", "sqlserver://me:a%40b%3F@localhost:1444?database=demo")
	t.Setenv("SQLSERVER_QUERY_TIMEOUT", "1s")
	c, err := FromEnv()
	if err != nil || c.Password != "a@b?" || c.Port != 1444 || c.QueryTimeout != time.Second {
		t.Fatal("env parsing")
	}
	for _, s := range []string{"", "http://user:pass@db?database=x", "sqlserver://me:x@db?database=t&encrypt=false", "sqlserver://me:x@db?database=t&database=x", "sqlserver://me:x@db:99999?database=t", "sqlserver://me:%@db?database=x"} {
		t.Setenv("SQLSERVER_URL", s)
		if _, err = FromEnv(); err != ErrConfig {
			t.Fatal("bad URL accepted")
		}
	}
}
func FuzzEnv(f *testing.F) {
	f.Add("sqlserver://user:pw@db?database=demo")
	f.Fuzz(func(t *testing.T, s string) {
		if strings.ContainsRune(s, 0) || len(s) > 8192 {
			return
		}
		t.Setenv("SQLSERVER_URL", s)
		c, err := FromEnv()
		if err != nil && err != ErrConfig {
			t.Fatal("unsafe parse error")
		}
		if err == nil {
			p, e := c.params()
			if e != nil || p.TLSConfig == nil {
				t.Fatal("invalid connector")
			}
		}
	})
}
func TestClassify(t *testing.T) {
	for n, k := range map[int32]Kind{1205: Deadlock, 1222: LockTimeout, 547: Constraint, 2627: Duplicate, 2601: Duplicate, 18456: Authentication, 88: Other} {
		err := Classify(fmt.Errorf("private: %w", mssql.Error{Number: n, Message: "private"}), false)
		var v mssql.Error
		var e *Error
		if !errors.As(err, &e) || e.Kind != k || !errors.As(err, &v) || v.Number != n || strings.Contains(err.Error(), "private") {
			t.Fatal(n)
		}
	}
	if !Classify(context.DeadlineExceeded, true).(*Error).OutcomeUnknown {
		t.Fatal("unsafe retry")
	}
}
func TestManager(t *testing.T) {
	if _, err := NewNamed(map[string]Config{"x": config(), "bad": {}}); err != ErrConfig {
		t.Fatal(err)
	}
	m, err := NewNamed(map[string]Config{"a": config(), "b": config()})
	if err != nil {
		t.Fatal(err)
	}
	a, _ := m.Connection("a")
	b, _ := m.Connection("b")
	if a == b || a.Stats().OpenConnections != 0 || a.Stats().MaxOpenConnections != 10 {
		t.Fatal("pool ownership")
	}
	if _, err = m.Connection("none"); err != ErrUnknown {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err = m.Ping(ctx); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err = m.Exec(ctx, "a", "SELECT 1"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if err = m.Query(ctx, "a", "SELECT 1", func(*sql.Rows) error { return nil }); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if err = m.Transaction(ctx, "a", sql.LevelDefault, 1, func(context.Context, *sql.Tx) error { return nil }); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err = Open(ctx, config()); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 32 {
		wg.Go(func() { m.Connection("a"); m.Close() })
	}
	wg.Wait()
	if _, err = m.Connection("a"); err != ErrClosed {
		t.Fatal(err)
	}
}
func BenchmarkConnection(b *testing.B) {
	m, err := NewManager(config())
	if err != nil {
		b.Fatal(err)
	}
	defer m.Close()
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_, _ = m.Connection("default")
	}
}
