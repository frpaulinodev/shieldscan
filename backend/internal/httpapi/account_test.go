package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"shieldscan/internal/auth"
	"shieldscan/internal/store"
)

type fakeAccounts struct {
	tokenHash string
	deleted   []string
	audits    []string
}

func (f *fakeAccounts) UserBySession(_ context.Context, h string, _ time.Time) (string, error) {
	if h == f.tokenHash {
		return "u1", nil
	}
	return "", store.ErrNotFound
}

func (f *fakeAccounts) ExportUser(_ context.Context, id string) (*store.UserExport, error) {
	return &store.UserExport{Email: "a@b.com", Plan: "free", Scans: []store.ExportScan{}, Monitors: []store.ExportMonitor{}}, nil
}

func (f *fakeAccounts) DeleteUser(_ context.Context, id string) error {
	f.deleted = append(f.deleted, id)
	return nil
}

func (f *fakeAccounts) Audit(_ context.Context, _, action string, _ []byte) error {
	f.audits = append(f.audits, action)
	return nil
}

func accountReq(s *Server, method, path, token string, csrf bool) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(""))
	if token != "" {
		req.AddCookie(&http.Cookie{Name: "ss_session", Value: token})
	}
	if csrf {
		req.AddCookie(&http.Cookie{Name: "ss_csrf", Value: "t"})
		req.Header.Set("X-CSRF-Token", "t")
	}
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	return rec
}

func TestAccountRequiresSession(t *testing.T) {
	s := testServer()
	if rec := accountReq(s, "GET", "/api/account/export", "x", false); rec.Code != 503 {
		t.Fatalf("sin store: %d", rec.Code)
	}
	s.SetAccountStore(&fakeAccounts{tokenHash: auth.HashToken("good")})
	if rec := accountReq(s, "GET", "/api/account/export", "", false); rec.Code != 401 {
		t.Fatalf("sin cookie: %d", rec.Code)
	}
	if rec := accountReq(s, "GET", "/api/account/export", "bad", false); rec.Code != 401 {
		t.Fatalf("cookie mala: %d", rec.Code)
	}
}

func TestExportOK(t *testing.T) {
	s := testServer()
	f := &fakeAccounts{tokenHash: auth.HashToken("good")}
	s.SetAccountStore(f)
	rec := accountReq(s, "GET", "/api/account/export", "good", false)
	if rec.Code != 200 || !strings.Contains(rec.Header().Get("Content-Disposition"), "attachment") {
		t.Fatalf("export: %d %v", rec.Code, rec.Header())
	}
	var e store.UserExport
	if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil || e.Email != "a@b.com" {
		t.Fatalf("cuerpo: %v %s", err, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "password") {
		t.Fatal("la exportación no debe incluir contraseñas")
	}
	if len(f.audits) != 1 || f.audits[0] != "account.export" {
		t.Fatalf("audit: %v", f.audits)
	}
}

func TestDeleteAccount(t *testing.T) {
	s := testServer()
	f := &fakeAccounts{tokenHash: auth.HashToken("good")}
	s.SetAccountStore(f)
	if rec := accountReq(s, "DELETE", "/api/account", "good", false); rec.Code != 403 || len(f.deleted) != 0 {
		t.Fatalf("sin CSRF debe bloquear: %d", rec.Code)
	}
	rec := accountReq(s, "DELETE", "/api/account", "good", true)
	if rec.Code != 204 || len(f.deleted) != 1 || f.deleted[0] != "u1" {
		t.Fatalf("delete: %d %v", rec.Code, f.deleted)
	}
	if !strings.Contains(rec.Header().Get("Set-Cookie"), "ss_session=;") && !strings.Contains(rec.Header().Get("Set-Cookie"), "Max-Age=0") {
		t.Fatalf("debe limpiar la cookie: %q", rec.Header().Get("Set-Cookie"))
	}
}
