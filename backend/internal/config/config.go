// Package config carga la configuración desde variables de entorno. by FR · FRPROGRAMITY
package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port         string
	ProKey       string // temporal hasta tener auth real (Fase 3)
	FreeDailyMax int
	AllowOrigin  string
	LogLevel     string
}

func Load() Config {
	return Config{
		Port:         get("PORT", "8080"),
		ProKey:       os.Getenv("SHIELDSCAN_PRO_KEY"),
		FreeDailyMax: getInt("FREE_DAILY_MAX", 3),
		AllowOrigin:  get("ALLOW_ORIGIN", "*"),
		LogLevel:     get("LOG_LEVEL", "info"),
	}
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
