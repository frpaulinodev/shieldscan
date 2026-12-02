package mailer

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMock(t *testing.T) {
	m := &Mock{}
	if err := m.Send(context.Background(), Message{To: "a@b.c", Subject: "s"}); err != nil {
		t.Fatal(err)
	}
	if got := m.Sent(); len(got) != 1 || got[0].To != "a@b.c" {
		t.Fatalf("sent = %+v", got)
	}
}

func TestResendOK(t *testing.T) {
	var got map[string]any
	var auth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		_ = json.NewDecoder(r.Body).Decode(&got)
		w.WriteHeader(200)
	}))
	defer srv.Close()
	r := Resend{APIKey: "re_test", From: "alertas@x.test", Endpoint: srv.URL}
	if err := r.Send(context.Background(), Message{To: "u@x.test", Subject: "Hola", Text: "cuerpo"}); err != nil {
		t.Fatal(err)
	}
	if auth != "Bearer re_test" || got["subject"] != "Hola" || got["from"] != "alertas@x.test" {
		t.Fatalf("auth=%q body=%v", auth, got)
	}
}

func TestResendErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "boom", 500)
	}))
	defer srv.Close()
	err := Resend{APIKey: "k", From: "f", Endpoint: srv.URL}.Send(context.Background(), Message{})
	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Fatalf("esperaba error 500, got %v", err)
	}
	if (Resend{}).Send(context.Background(), Message{}) == nil {
		t.Fatal("sin clave debe fallar")
	}
}
