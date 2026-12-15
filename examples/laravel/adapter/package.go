// Package adapter registers an externally owned manager with Laravel Go v0.3.0.
package adapter

import (
	"context"
	server "github.com/abdulsalamalkhatib96/laravel-go-sqlserver"
	laravel "go.laravel.com"
)

type Package struct{ Manager *server.Manager }

var _ laravel.Package = Package{}

func (p Package) Register(r *laravel.Registrar) error {
	if p.Manager == nil {
		return server.ErrConfig
	}
	r.Services(p.Manager)
	return nil
}
func From(ctx context.Context) *server.Manager { return laravel.ServicesOf[*server.Manager](ctx) }
