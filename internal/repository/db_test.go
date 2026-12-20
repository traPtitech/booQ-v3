package repository

import (
	"context"
	"database/sql"
	"log"
	"os"
	"testing"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/mariadb"
)

var db *sql.DB

func TestMain(m *testing.M) {
	ctx := context.Background()
	container, err := mariadb.Run(ctx,
		"mariadb:12.2.2@sha256:350261292d0129fd4b24f537dcf05ecd3ebe34d39d5b592af551f38310e7a167",
		mariadb.WithDatabase("testdb"),
		mariadb.WithUsername("testuser"),
		mariadb.WithPassword("testpass"),
		mariadb.WithScripts("../../db/schema.sql"),
	)
	if err != nil {
		log.Fatalf("failed to start MariaDB testcontainer: %v", err)
	}

	conn, err := container.ConnectionString(ctx,
		"charset=utf8mb4",
		"parseTime=true",
		"loc=Asia%2FTokyo",
		"allowNativePasswords=true",
	)
	if err != nil {
		log.Fatalf("failed to get connection string: %v", err)
	}

	db, err = sql.Open("mysql", conn)
	if err != nil {
		log.Fatalf("failed to connect test database: %v", err)
	}

	code := m.Run()

	if err := db.Close(); err != nil {
		log.Printf("failed to close test database: %v", err)
	}

	if err := testcontainers.TerminateContainer(container); err != nil {
		log.Printf("failed to terminate testcontainer: %v", err)
	}

	os.Exit(code)
}

func setupTestDB(t *testing.T) *sql.DB {
	t.Helper()

	t.Cleanup(func() {
		for _, table := range []string{
			"files",
			"group_admins",
			"owner_groups",
			"transactions",
			"transaction_requests",
			"ownerships",
			"comments",
			"likes",
			"tags",
			"item_isbns",
			"items",
		} {
			if _, err := db.Exec("DELETE FROM " + table); err != nil {
				t.Fatalf("clean up %s: %v", table, err)
			}
		}
	})

	return db
}
