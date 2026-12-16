package repository

import (
	"database/sql"
	"fmt"
	"os"
	"time"

	"github.com/go-sql-driver/mysql"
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
