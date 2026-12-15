package sqlserver

import (
	"context"
	"database/sql/driver"
	"errors"
	"net"
)

type Kind string

const (
	Other             Kind = "operation failed"
	Duplicate         Kind = "duplicate key"
	Constraint        Kind = "constraint violation"
	Deadlock          Kind = "deadlock victim"
	LockTimeout       Kind = "lock timeout"
	Authentication    Kind = "login failed"
	ConnectionFailure Kind = "connection failed"
	Canceled          Kind = "canceled"
	Timeout           Kind = "deadline exceeded"
)

type Error struct {
	Kind   Kind
	Number int32
	// OutcomeUnknown indicates an ambiguous write or commit. Never replay it automatically.
	OutcomeUnknown bool
	cause          error
}

func (e *Error) Error() string    { return "sqlserver: " + string(e.Kind) }
func (e *Error) Unwrap() error    { return e.cause }
func (e *Error) GoString() string { return e.Error() }

// Classify preserves the original error for trusted diagnostics only.
func Classify(err error, write bool) error {
	if err == nil {
		return nil
	}
	e := &Error{Kind: Other, cause: err}
	var vendor interface{ SQLErrorNumber() int32 }
	var network net.Error
	if errors.As(err, &vendor) {
		e.Number = vendor.SQLErrorNumber()
	}
	switch e.Number {
	case 1205:
		e.Kind = Deadlock
	case 1222:
		e.Kind = LockTimeout
	case 2601, 2627:
		e.Kind = Duplicate
	case 547:
		e.Kind = Constraint
	case 18456, 18452:
		e.Kind = Authentication
	default:
		switch {
		case errors.Is(err, context.Canceled):
			e.Kind = Canceled
		case errors.Is(err, context.DeadlineExceeded):
			e.Kind = Timeout
		case errors.As(err, &network) && network.Timeout():
			e.Kind = Timeout
		case network != nil || errors.Is(err, driver.ErrBadConn):
			e.Kind = ConnectionFailure
		}
	}
	e.OutcomeUnknown = write && (e.Kind == Canceled || e.Kind == Timeout || e.Kind == ConnectionFailure || e.Kind == Other)
	return e
}
