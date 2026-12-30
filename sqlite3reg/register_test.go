package sqlite3reg

import (
	"database/sql"
	"testing"
)

// Regress https://github.com/FloatTech/ZeroBot-Plugin-Dynamic/issues/3
func TestSqlite3DriverRegistered(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open(sqlite3): %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatalf("ping sqlite3 memory db: %v", err)
	}
}
