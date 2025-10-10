package database

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

type MySqlDB struct {
	*sql.DB
}

func NewConnection() (*MySqlDB, error) {
	MYSQL_URL := os.Getenv("MYSQL_URL")

	database, err := sql.Open("mysql", MYSQL_URL)
	if err != nil {
		return nil, err
	}

	err = database.Ping()
	if err != nil {
		return nil, err
	}

	fmt.Println("connected db")
	return &MySqlDB{database}, nil
}

func (db *MySqlDB) Close() error {
	return db.DB.Close()
}
