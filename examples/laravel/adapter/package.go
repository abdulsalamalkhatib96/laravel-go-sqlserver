// Package adapter preserves the demo import path while exercising the public adapter.
package adapter

import (
	"context"

	server "github.com/abdulsalamalkhatib96/laravel-go-sqlserver"
	bridge "github.com/abdulsalamalkhatib96/laravel-go-sqlserver/laravel"
)

type Package = bridge.Package

func From(ctx context.Context) *server.Manager { return bridge.From(ctx) }
