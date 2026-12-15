package sqlserver

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"sync"
	"time"

	mssql "github.com/microsoft/go-mssqldb"
)

var (
	ErrClosed  = errors.New("sqlserver: manager closed")
	ErrUnknown = errors.New("sqlserver: unknown connection")
)

type pool struct {
	db             *sql.DB
	connect, query time.Duration
}

func prepare(c Config) (pool, error) {
	c, err := c.normalize()
	if err != nil {
		return pool{}, err
	}
	p, err := c.params()
	if err != nil {
		return pool{}, err
	}
	db := sql.OpenDB(mssql.NewConnectorConfig(p))
	db.SetMaxOpenConns(c.MaxOpen)
	db.SetMaxIdleConns(c.MaxIdle)
	db.SetConnMaxLifetime(c.MaxLifetime)
	return pool{db, c.ConnectTimeout, c.QueryTimeout}, nil
}
func (p pool) ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, p.connect)
	defer cancel()
	err := Classify(p.db.PingContext(ctx), false)
	if e, ok := err.(*Error); ok && e.Kind == Other {
		e.Kind = ConnectionFailure
	}
	return err
}

// Open verifies connectivity. Caller owns the returned database.
func Open(ctx context.Context, c Config) (*sql.DB, error) {
	p, err := prepare(c)
	if err != nil {
		return nil, err
	}
	if err = p.ping(ctx); err != nil {
		_ = p.db.Close()
		return nil, err
	}
	return p.db, nil
}

// Manager owns a fixed set of lazy pools. Do not copy a Manager.
type Manager struct {
	mu       sync.RWMutex
	pools    map[string]pool
	closed   bool
	closeErr error
}

func NewManager(c Config) (*Manager, error) { return NewNamed(map[string]Config{"default": c}) }
func NewNamed(configs map[string]Config) (*Manager, error) {
	if len(configs) == 0 {
		return nil, ErrConfig
	}
	m := &Manager{pools: make(map[string]pool)}
	for name, c := range configs {
		if strings.TrimSpace(name) == "" {
			_ = m.Close()
			return nil, ErrConfig
		}
		p, err := prepare(c)
		if err != nil {
			_ = m.Close()
			return nil, err
		}
		m.pools[name] = p
	}
	return m, nil
}
func (m *Manager) get(name string) (pool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.closed {
		return pool{}, ErrClosed
	}
	p, ok := m.pools[name]
	if !ok {
		return pool{}, ErrUnknown
	}
	return p, nil
}

// Connection borrows a pool. Use your own deadlines for direct calls.
func (m *Manager) Connection(name string) (*sql.DB, error) { p, err := m.get(name); return p.db, err }
func (m *Manager) Ping(ctx context.Context) error {
	m.mu.RLock()
	closed := m.closed
	m.mu.RUnlock()
	if closed {
		return ErrClosed
	}
	for _, p := range m.pools {
		if err := p.ping(ctx); err != nil {
			return err
		}
	}
	return nil
}
func (m *Manager) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.closed {
		m.closed = true
		for _, p := range m.pools {
			m.closeErr = errors.Join(m.closeErr, Classify(p.db.Close(), false))
		}
	}
	return m.closeErr
}
func (m *Manager) Exec(ctx context.Context, name, statement string, args ...any) (sql.Result, error) {
	p, err := m.get(name)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, p.query)
	defer cancel()
	res, err := p.db.ExecContext(ctx, statement, args...)
	return res, Classify(err, true)
}

// Query is for reads. The callback consumes rows before the deadline and must not retain them.
func (m *Manager) Query(ctx context.Context, name, statement string, consume func(*sql.Rows) error, args ...any) error {
	if consume == nil {
		return ErrConfig
	}
	p, err := m.get(name)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, p.query)
	defer cancel()
	rows, err := p.db.QueryContext(ctx, statement, args...)
	if err != nil {
		return Classify(err, false)
	}
	defer rows.Close()
	if err = consume(rows); err != nil {
		return Classify(err, false)
	}
	return Classify(errors.Join(rows.Close(), rows.Err()), false)
}
