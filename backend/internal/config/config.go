// Package config carga la configuración desde variables de entorno. by FR · FRPROGRAMITY
package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port         string
	ProKey       string // temporal hasta tener auth real (Fase 3)
	FreeDailyMax int
	AllowOrigin  string
	LogLevel     string
	Env          string // development | production

	AgencyKey       string // temporal hasta tener auth + Stripe
	DatabaseURL     string
	ResendKey       string
	MailFrom        string
	MonitorInterval time.Duration
	IPSalt          string // sal para hashear IPs y dominios (contadores de impacto)
}

func Load() Config {
	env := get("APP_ENV", "development")
	def := "*"
	if env == "production" {
		def = "" // en producción CORS solo con ALLOW_ORIGIN explícito (nunca *)
	}
	cfg := Config{
		Port:         get("PORT", "8080"),
		ProKey:       os.Getenv("SHIELDSCAN_PRO_KEY"),
		FreeDailyMax: getInt("FREE_DAILY_MAX", 3),
		AllowOrigin:  get("ALLOW_ORIGIN", def),
		LogLevel:     get("LOG_LEVEL", "info"),
		Env:          env,

		AgencyKey:       os.Getenv("SHIELDSCAN_AGENCY_KEY"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		ResendKey:       os.Getenv("RESEND_API_KEY"),
		MailFrom:        get("MAIL_FROM", "ShieldScan <alertas@shieldscan.example>"),
		IPSalt:          get("IP_HASH_SALT", "dev-salt-change-me"),
		MonitorInterval: getDuration("MONITOR_INTERVAL", 15*time.Minute),
	}
	if env == "production" && cfg.AllowOrigin == "*" {
		cfg.AllowOrigin = ""
	}
	return cfg
}

func get(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func getInt(k string, def int) int {
	if n, err := strconv.Atoi(os.Getenv(k)); err == nil && n > 0 {
		return n
	}
	return def
}

func getDuration(k string, def time.Duration) time.Duration {
	if d, err := time.ParseDuration(os.Getenv(k)); err == nil && d >= time.Minute {
		return d
	}
	return def
}
