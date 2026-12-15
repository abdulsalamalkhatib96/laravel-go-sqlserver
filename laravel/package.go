// Package laravel registers an externally owned manager with Laravel Go v0.3.0.
package laravel

import (
	"context"
	server "github.com/abdulsalamalkhatib96/laravel-go-sqlserver"
	framework "go.laravel.com"
)

type Package struct{ Manager *server.Manager }

var _ framework.Package = Package{}

func (p Package) Register(r *framework.Registrar) error {
	if p.Manager == nil {
		return server.ErrConfig
	}
	r.Services(p.Manager)
	return nil
}
func From(ctx context.Context) *server.Manager { return framework.ServicesOf[*server.Manager](ctx) }
