package store

import "testing"

func TestHashIP(t *testing.T) {
	a, b := HashIP("sal1", "1.2.3.4"), HashIP("sal2", "1.2.3.4")
	if a == b || len(a) != 64 || a == "1.2.3.4" {
		t.Fatalf("hash inválido: %s %s", a, b)
	}
	if a != HashIP("sal1", "1.2.3.4") {
		t.Fatal("el hash debe ser determinista")
	}
}

func TestNullable(t *testing.T) {
	if nullable("") != nil || nullable("x") != "x" {
		t.Fatal("nullable incorrecto")
	}
}
