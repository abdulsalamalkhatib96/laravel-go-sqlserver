package main

import (
	"context"
	"errors"
	"example.com/demo/adapter"
	"fmt"
	server "github.com/abdulsalamalkhatib96/laravel-go-sqlserver"
	laravel "go.laravel.com"
	"log"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
func run() error {
	cfg, err := server.FromEnv()
	if err != nil {
		return err
	}
	m, err := server.NewManager(cfg)
	if err != nil {
		return err
	}
	defer m.Close()
	app, err := laravel.New(laravel.Options{Packages: []laravel.Package{adapter.Package{Manager: m}}})
	if err != nil {
		return errors.New("Laravel startup failed")
	}
	defer app.Close()
	ctx := app.Context(context.Background())
	if err = adapter.From(ctx).Ping(ctx); err != nil {
		return err
	}
	fmt.Println("SQL Server connected")
	return nil
}
