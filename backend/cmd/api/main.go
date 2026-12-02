// ShieldScan API — escáner de seguridad web. by FR · FRPROGRAMITY
package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	"shieldscan/internal/config"
	"shieldscan/internal/httpapi"
	"shieldscan/internal/scanner"
)

func main() {
	cfg := config.Load()
	var lvl slog.Level
	_ = lvl.UnmarshalText([]byte(cfg.LogLevel))
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lvl})))

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           httpapi.New(cfg, scanner.DefaultChecks()).Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      45 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	slog.Info("ShieldScan API by FR · FRPROGRAMITY", "addr", srv.Addr)
	if err := srv.ListenAndServe(); err != nil {
		slog.Error("servidor detenido", "err", err)
		os.Exit(1)
	}
}
