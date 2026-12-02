package config

import "testing"

func TestLoadDefaultsAndEnv(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("FREE_DAILY_MAX", "")
	c := Load()
	if c.Port != "8080" || c.FreeDailyMax != 3 {
		t.Fatalf("defaults incorrectos: %+v", c)
	}
	t.Setenv("PORT", "9000")
	t.Setenv("FREE_DAILY_MAX", "5")
	c = Load()
	if c.Port != "9000" || c.FreeDailyMax != 5 {
		t.Fatalf("env ignorado: %+v", c)
	}
}

func TestProductionNeverWildcardCORS(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("ALLOW_ORIGIN", "*")
	if c := Load(); c.AllowOrigin != "" {
		t.Fatalf("producción no debe permitir *: %q", c.AllowOrigin)
	}
	t.Setenv("ALLOW_ORIGIN", "https://app.example")
	if c := Load(); c.AllowOrigin != "https://app.example" {
		t.Fatalf("origen explícito ignorado: %q", c.AllowOrigin)
	}
}
