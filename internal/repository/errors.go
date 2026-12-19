package repository

import "github.com/go-sql-driver/mysql"

var errDuplicateEntry = &mysql.MySQLError{
	Number: 1062,
}
