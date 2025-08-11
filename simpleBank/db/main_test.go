package db

import (
	"database/sql"
	"log"
	"os"
	"testing"

	_ "github.com/lib/pq" // PostgreSQL driver
)

var testQueries *Queries

func TestMain(m *testing.M) {
	conn, err := sql.Open("postgres", "postgresql://postgres:intel@core77@localhost:5432/simple_bank?sslmode=disable")
	if err != nil {
		log.Fatal("can't connect to db:", err)
	}
	testQueries = New(conn)
	os.Exit(m.Run())
}
