package migrations

import (
	"context"
	_ "embed"
	"time"

	"backend/internal/configuration"
	"backend/internal/repository/mysql"
)

//go:embed 001_create_posts.sql
var postsMigration string

func Run(settings configuration.Database) error {
	settings.Name = ""
	db, err := mysql.Open(settings)
	if err != nil {
		return err
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if _, err = db.ExecContext(ctx, "CREATE DATABASE IF NOT EXISTS article CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci"); err != nil {
		return err
	}
	// A dedicated connection ensures USE applies to the following statement.
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	if _, err = conn.ExecContext(ctx, "USE article"); err != nil {
		return err
	}
	_, err = conn.ExecContext(ctx, postsMigration)
	return err
}
