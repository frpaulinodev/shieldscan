//go:build integration

// Requiere TEST_DATABASE_URL (Postgres de prueba con migraciones aplicadas) y el driver pgx:
//
//	go get github.com/jackc/pgx/v5/stdlib
package store

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func testStore(t *testing.T) *Store {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL no definida")
	}
	db, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return New(db)
}

func TestScansCleanupAndDelete(t *testing.T) {
	s, ctx := testStore(t), context.Background()
	uid, err := s.CreateUser(ctx, time.Now().Format("150405.000000")+"@t.dev", "hash")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SaveScan(ctx, uid, "example.com", 90, "A", []byte("[]")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SaveScan(ctx, "", "anon.com", 50, "C", []byte("[]")); err != nil {
		t.Fatal(err)
	}
	if rows, _ := s.ListScans(ctx, uid, 10); len(rows) != 1 {
		t.Fatalf("historial: %d", len(rows))
	}
	if n, err := s.IncrementUsage(ctx, "k", time.Now()); err != nil || n < 1 {
		t.Fatal(n, err)
	}
	if sc, _, err := s.Cleanup(ctx, time.Now().Add(8*24*time.Hour)); err != nil || sc < 1 {
		t.Fatalf("cleanup: %d %v", sc, err)
	}
	if err := s.DeleteUser(ctx, uid); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteUser(ctx, uid); err != ErrNotFound {
		t.Fatalf("esperaba ErrNotFound, got %v", err)
	}
}
