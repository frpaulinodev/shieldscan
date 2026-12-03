package auth

import "testing"

func TestPassword(t *testing.T) {
	h, err := HashPassword("clave-secreta-1")
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := CheckPassword("clave-secreta-1", h); !ok || err != nil {
		t.Errorf("correcta: %v %v", ok, err)
	}
	if ok, _ := CheckPassword("otra", h); ok {
		t.Error("incorrecta aceptada")
	}
	h2, _ := HashPassword("clave-secreta-1")
	if h == h2 {
		t.Error("la sal debe variar")
	}
	for _, bad := range []string{"", "x$y", "$bcrypt$v=19$m=1,t=1,p=1$aa$bb", "$argon2id$v=19$m=x$aa$bb", "$argon2id$v=19$m=1,t=1,p=1$!!$bb", "$argon2id$v=19$m=1,t=1,p=1$aa$!!"} {
		if _, err := CheckPassword("a", bad); err == nil {
			t.Errorf("hash inválido aceptado: %q", bad)
		}
	}
}
