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

func TestMonitorsAndBadge(t *testing.T) {
	s, ctx := testStore(t), context.Background()
	uid, err := s.CreateUser(ctx, "mon"+time.Now().Format("150405.000000")+"@t.dev", "hash")
	if err != nil {
		t.Fatal(err)
	}
	defer s.DeleteUser(ctx, uid)
	host := "mon" + time.Now().Format("150405000000") + ".example.com"
	var id string
	if err := s.db.QueryRowContext(ctx,
		`INSERT INTO monitors (user_id, target_host, frequency, alert_email) VALUES ($1,$2,'daily','a@t.dev') RETURNING id`,
		uid, host).Scan(&id); err != nil {
		t.Fatal(err)
	}
	has := func(ms []Monitor) bool {
		for _, m := range ms {
			if m.ID == id {
				return true
			}
		}
		return false
	}
	now := time.Now()
	if ms, err := s.DueMonitors(ctx, now, 1000); err != nil || !has(ms) {
		t.Fatalf("un monitor nuevo debe estar vencido: %v", err)
	}
	if _, ok, _ := s.PreviousScore(ctx, uid, host); ok {
		t.Fatal("aún no hay nota previa")
	}
	if g, ok, _ := s.PublicGrade(ctx, host); ok {
		t.Fatalf("sin escaneos no hay badge: %q", g)
	}
	m := Monitor{ID: id, UserID: uid, Host: host}
	if err := s.RecordRun(ctx, m, 77, "C", []byte("[]"), true, now); err != nil {
		t.Fatal(err)
	}
	if n, ok, err := s.PreviousScore(ctx, uid, host); err != nil || !ok || n != 77 {
		t.Fatalf("nota previa: %d %v %v", n, ok, err)
	}
	if g, ok, err := s.PublicGrade(ctx, host); err != nil || !ok || g != "C" {
		t.Fatalf("badge: %q %v %v", g, ok, err)
	}
	if ms, _ := s.DueMonitors(ctx, now.Add(time.Hour), 1000); has(ms) {
		t.Fatal("un monitor diario recién corrido no debe estar vencido")
	}
	if ms, _ := s.DueMonitors(ctx, now.Add(25*time.Hour), 1000); !has(ms) {
		t.Fatal("un monitor diario debe vencer a las 24 h")
	}
	// Un escaneo fallido solo marca la corrida y no crea filas en scans.
	if err := s.RecordRun(ctx, m, 0, "", nil, false, now.Add(26*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if n, _, _ := s.PreviousScore(ctx, uid, host); n != 77 {
		t.Fatalf("la corrida fallida no debe crear escaneos: %d", n)
	}
}

func TestConsentExportDelete(t *testing.T) {
	s, ctx := testStore(t), context.Background()
	email := time.Now().Format("150405.000000") + "@c.dev"
	if _, err := s.CreateUserWithConsent(ctx, email, "h", false, time.Now()); err != ErrTermsNotAccepted {
		t.Fatalf("sin aceptar debe fallar: %v", err)
	}
	uid, err := s.CreateUserWithConsent(ctx, email, "h", true, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SaveScan(ctx, uid, "example.com", 90, "A", []byte("[]")); err != nil {
		t.Fatal(err)
	}
	e, err := s.ExportUser(ctx, uid)
	if err != nil || e.Email != email || len(e.Scans) != 1 || e.TermsVersion != TermsVersion || e.TermsAcceptedAt == nil {
		t.Fatalf("export: %+v %v", e, err)
	}
	if err := s.DeleteUser(ctx, uid); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ExportUser(ctx, uid); err != ErrNotFound {
		t.Fatalf("tras borrar: %v", err)
	}
}

func TestImpactIntegration(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	before, err := s.ImpactTotals(ctx)
	if err != nil {
		t.Fatal(err)
	}
	h := "test-host-hash-" + time.Now().Format(time.RFC3339Nano)
	for _, sc := range []int{50, 70, 90} { // sube dos veces: se cuenta una sola mejora
		if err := s.RecordImpact(ctx, h, sc, 3); err != nil {
			t.Fatal(err)
		}
	}
	after, _ := s.ImpactTotals(ctx)
	if after.ScansTotal-before.ScansTotal != 3 || after.FindingsDetected-before.FindingsDetected != 9 ||
		after.SitesImproved-before.SitesImproved != 1 {
		t.Fatalf("totales inesperados: %+v -> %+v", before, after)
	}
}
