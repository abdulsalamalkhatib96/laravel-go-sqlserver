package laravel_test

import (
	"context"
	server "github.com/abdulsalamalkhatib96/laravel-go-sqlserver"
	adapter "github.com/abdulsalamalkhatib96/laravel-go-sqlserver/laravel"
	laravel "go.laravel.com"
	"testing"
)

func TestServices(t *testing.T) {
	m, err := server.NewManager(server.Config{Host: "localhost", Database: "demo", User: "user", Password: t.Name()})
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	app, err := laravel.New(laravel.Options{Packages: []laravel.Package{adapter.Package{Manager: m}}})
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	if adapter.From(app.Context(context.Background())) != m {
		t.Fatal("manager identity changed")
	}
}
