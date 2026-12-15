package sqlserver

import (
	"context"
	"database/sql"
	"errors"
	"math/rand/v2"
	"time"
)

// Transaction runs fn once unless attempts (1..5) explicitly permits full
// callback replay on SQL Server error 1205. fn must not commit or roll back.
func (m *Manager) Transaction(ctx context.Context, name string, level sql.IsolationLevel, attempts int, fn func(context.Context, *sql.Tx) error) error {
	if attempts < 1 || attempts > 5 || fn == nil {
		return ErrConfig
	}
	p, err := m.get(name)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, p.query)
	defer cancel()
	for i := 1; ; i++ {
		err, retry := runTx(ctx, p.db, level, fn)
		if !retry || i >= attempts {
			return err
		}
		select {
		case <-ctx.Done():
			return Classify(ctx.Err(), false)
		case <-time.After(time.Duration(10+rand.IntN(25*i)) * time.Millisecond):
		}
	}
}
func runTx(ctx context.Context, db *sql.DB, level sql.IsolationLevel, fn func(context.Context, *sql.Tx) error) (error, bool) {
	tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: level})
	if err != nil {
		return Classify(err, false), false
	}
	defer tx.Rollback()
	if err = fn(ctx, tx); err != nil {
		rb := tx.Rollback()
		if rb != nil && !errors.Is(rb, sql.ErrTxDone) {
			return Classify(errors.Join(rb, err), true), false
		}
		e := Classify(err, false).(*Error)
		return e, e.Kind == Deadlock && ctx.Err() == nil
	}
	err = Classify(tx.Commit(), true)
	if e, ok := err.(*Error); ok {
		e.OutcomeUnknown = true
	}
	return err, false
}
