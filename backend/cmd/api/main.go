// ShieldScan API — escáner de seguridad web. by FR · FRPROGRAMITY
package main

import (
	"context"
	"database/sql"
	"log/slog"
	"net/http"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // driver "pgx" para database/sql

	"shieldscan/internal/billing"
	"shieldscan/internal/config"
	"shieldscan/internal/httpapi"
	"shieldscan/internal/mailer"
	"shieldscan/internal/monitor"
	"shieldscan/internal/scanner"
	"shieldscan/internal/store"
)

func main() {
	cfg := config.Load()
	var lvl slog.Level
	_ = lvl.UnmarshalText([]byte(cfg.LogLevel))
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lvl})))

	checks := scanner.DefaultChecks()
	api := httpapi.New(cfg, checks)
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	if cfg.DatabaseURL != "" {
		startData(ctx, cfg, checks, api)
	} else {
		slog.Warn("DATABASE_URL vacío: sin monitoreo ni badge con notas (modo solo escáner)")
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           api.Handler(),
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

// startData conecta la base de datos, habilita el badge con notas reales y arranca el worker de monitoreo.
func startData(ctx context.Context, cfg config.Config, checks []scanner.Check, api *httpapi.Server) {
	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		slog.Error("no se pudo abrir la base de datos", "err", err)
		os.Exit(1)
	}
	st := store.New(db)
	api.SetBadgeSource(st)
	api.SetAccountStore(st)
	api.SetImpactSource(st, cfg.IPSalt)
	api.SetUsers(st)
	api.SetMonitors(st)

	var mail mailer.Sender = mailer.LogSender{}
	if cfg.ResendKey != "" {
		mail = mailer.Resend{APIKey: cfg.ResendKey, From: cfg.MailFrom}
	}
	setupBilling(ctx, cfg, st, mail, api)
	w := monitor.NewWorker(st, func(ctx context.Context, host string) (*scanner.Report, error) {
		return scanner.Scan(ctx, "https://"+host, checks)
	}, mail)
	w.Interval = cfg.MonitorInterval
	go w.Run(ctx)
}

// setupBilling conecta Stripe (modo test salvo STRIPE_ALLOW_LIVE) y el aviso de fin de prueba.
func setupBilling(ctx context.Context, cfg config.Config, st *store.Store, mail mailer.Sender, api *httpapi.Server) {
	go billing.RunTrialNotifier(ctx, st, mail)
	pay, err := billing.NewStripe(billing.StripeConfig{
		SecretKey: cfg.StripeSecret, WebhookSecret: cfg.StripeWebhook, AllowLive: cfg.StripeAllowLive,
		PriceProMonth: cfg.PriceProMonth, PriceProYear: cfg.PriceProYear, PriceAgency: cfg.PriceAgency,
		SuccessURL: cfg.AppURL + "/#/facturacion?pago=ok", CancelURL: cfg.AppURL + "/#/precios",
		ReturnURL: cfg.AppURL + "/#/facturacion",
	})
	if err != nil {
		slog.Warn("Stripe desactivado (los planes por cuenta siguen activos)", "err", err)
		api.SetBilling(st, nil, nil)
		return
	}
	api.SetBilling(st, pay, &billing.Webhook{Secret: cfg.StripeWebhook, Store: st, Mail: mail})
}
