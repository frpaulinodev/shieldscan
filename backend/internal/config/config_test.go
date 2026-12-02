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
