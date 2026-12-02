package store

import (
	"testing"
	"time"
)

func TestCreateUserWithConsentRequiresAcceptance(t *testing.T) {
	s := New(nil) // no toca la BD: debe fallar antes de consultar
	if _, err := s.CreateUserWithConsent(nil, "a@b.com", "h", false, time.Now()); err != ErrTermsNotAccepted {
		t.Fatalf("got %v", err)
	}
}
