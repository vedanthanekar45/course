package db

import (
	"testing"
	"database/sql"
	"log"
	"os"

	_ "github.com/lib/pq"
)

const (
	dbDriver = "postgres"
	dbSource = "postgresql://postgres:root@localhost:5433/bank?sslmode=disable"
)

var testQueries *Queries

func TestMain (m *testing.M) {
	conn, err := sql.Open(dbDriver, dbSource)
	if err != nil {
		log.Fatal("cannot connect to the database: ", err)
	}

	testQueries = New(conn)
	os.Exit(m,Run()))
}