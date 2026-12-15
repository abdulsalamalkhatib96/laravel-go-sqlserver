package main

import (
	"context"
	"database/sql"
	"fmt"
	server "github.com/abdulsalamalkhatib96/laravel-go-sqlserver"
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
	ctx := context.Background()
	if err = m.Ping(ctx); err != nil {
		return err
	}
	return m.Query(ctx, "default", "SELECT CAST(@p1 AS nvarchar(50))", func(rows *sql.Rows) error {
		if !rows.Next() {
			if err := rows.Err(); err != nil {
				return err
			}
			return sql.ErrNoRows
		}
		var value string
		if err := rows.Scan(&value); err != nil {
			return err
		}
		fmt.Println(value)
		return nil
	}, "مرحبا")
}
