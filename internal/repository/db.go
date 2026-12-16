package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/traPtitech/booQ-v3/internal/domain"
	"github.com/traPtitech/booQ-v3/internal/repository/sqlc"
)

func NewDB() (*sql.DB, error) {
	jst, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		return nil, err
	}

	conf := mysql.Config{
		User:      os.Getenv("NS_MARIADB_USER"),
		Passwd:    os.Getenv("NS_MARIADB_PASSWORD"),
		Net:       "tcp",
		Addr:      fmt.Sprintf("%s:%s", os.Getenv("NS_MARIADB_HOSTNAME"), os.Getenv("NS_MARIADB_PORT")),
		DBName:    os.Getenv("NS_MARIADB_DATABASE"),
		ParseTime: true,
		Collation: "utf8mb4_unicode_ci",
		Loc:       jst,
	}

	db, err := sql.Open("mysql", conf.FormatDSN())
	if err != nil {
		return nil, err
	}

	return db, err
}

func withTx(
	ctx context.Context,
	db *sql.DB,
	opts *sql.TxOptions,
	fn func(*sqlc.Queries) error,
) error {
	tx, err := db.BeginTx(ctx, opts)
	if err != nil {
		return err
	}

	defer func() {
		_ = tx.Rollback()
	}()

	err = fn(sqlc.New(tx))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNotFound
	}
	if err != nil {
		return err
	}

	return tx.Commit()
}
