// Command migrate demonstrates a forward-only, application-owned migration.
package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	_ "embed"
	"errors"
	s "github.com/abdulsalamalkhatib96/laravel-go-sqlserver"
	"log"
	"os"
)

//go:embed 001_notes.sql
var script string

func main() {
	if os.Getenv("APPLY_NOTES_MIGRATION") != "yes" {
		log.Fatal("set APPLY_NOTES_MIGRATION=yes to deploy the demo schema")
	}
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
func run() error {
	c, err := s.FromEnv()
	if err != nil {
		return err
	}
	m, err := s.NewManager(c)
	if err != nil {
		return err
	}
	defer m.Close()
	return m.Transaction(context.Background(), "default", sql.LevelSerializable, 1, apply)
}
func apply(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `DECLARE @rc int;
 EXEC @rc=sys.sp_getapplock @Resource=N'notes-migrations', @LockMode='Exclusive', @LockOwner='Transaction', @LockTimeout=5000;
 IF @rc < 0 THROW 50001, 'Migration lock failed', 1;
 IF OBJECT_ID(N'dbo.notes_versions',N'U') IS NULL
 CREATE TABLE dbo.notes_versions(version int PRIMARY KEY, digest binary(32) NOT NULL);`)
	if err != nil {
		return err
	}
	digest := sha256.Sum256([]byte(script))
	var previous []byte
	err = tx.QueryRowContext(ctx, "SELECT digest FROM dbo.notes_versions WHERE version=@p1", 1).Scan(&previous)
	if err == nil {
		if string(previous) != string(digest[:]) {
			return errors.New("migration checksum mismatch")
		}
		return nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if _, err = tx.ExecContext(ctx, script); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "INSERT dbo.notes_versions(version,digest) VALUES (@p1,@p2)", 1, digest[:])
	return err
}
