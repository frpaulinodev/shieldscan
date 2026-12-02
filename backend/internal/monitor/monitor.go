// Package monitor ejecuta los escaneos programados y envía alertas por email. by FR · FRPROGRAMITY
package monitor

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"shieldscan/internal/mailer"
	"shieldscan/internal/scanner"
	"shieldscan/internal/store"
)

// CertWarnDays: se avisa cuando el certificado vence en menos de estos días.
const CertWarnDays = 14

// Store es lo que el worker necesita de la base de datos (lo implementa *store.Store).
type Store interface {
	DueMonitors(ctx context.Context, now time.Time, limit int) ([]store.Monitor, error)
	PreviousScore(ctx context.Context, userID, host string) (int, bool, error)
	RecordRun(ctx context.Context, m store.Monitor, score int, grade string, findingsJSON []byte, ok bool, now time.Time) error
}

// ScanFunc escanea un host (en producción envuelve scanner.Scan, que ya aplica el anti-SSRF).
type ScanFunc func(ctx context.Context, host string) (*scanner.Report, error)

// Worker procesa los monitores vencidos.
type Worker struct {
	Store       Store
	Scan        ScanFunc
	Mail        mailer.Sender
	Now         func() time.Time
	Interval    time.Duration // cada cuánto busca monitores vencidos
	BatchSize   int
	ScanTimeout time.Duration
}

// NewWorker crea un worker con valores por defecto razonables.
func NewWorker(st Store, scan ScanFunc, mail mailer.Sender) *Worker {
	return &Worker{Store: st, Scan: scan, Mail: mail, Now: time.Now, Interval: 15 * time.Minute, BatchSize: 50, ScanTimeout: 30 * time.Second}
}

// Run corre hasta que ctx se cancele.
func (w *Worker) Run(ctx context.Context) {
	t := time.NewTicker(w.Interval)
	defer t.Stop()
	for {
		if n, err := w.RunOnce(ctx); err != nil {
			slog.Error("monitor: ciclo con error", "err", err)
		} else if n > 0 {
			slog.Info("monitor: ciclo completo", "monitores", n)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// RunOnce procesa un lote de monitores vencidos y devuelve cuántos procesó.
func (w *Worker) RunOnce(ctx context.Context) (int, error) {
	now := w.Now()
	due, err := w.Store.DueMonitors(ctx, now, w.BatchSize)
	if err != nil {
		return 0, err
	}
	for _, m := range due {
		if ctx.Err() != nil {
			return 0, ctx.Err()
		}
		w.process(ctx, m, now)
	}
	return len(due), nil
}

func (w *Worker) process(ctx context.Context, m store.Monitor, now time.Time) {
	log := slog.With("monitor", m.ID, "host", m.Host)
	sctx, cancel := context.WithTimeout(ctx, w.ScanTimeout)
	defer cancel()
	rep, err := w.Scan(sctx, m.Host)
	if err != nil {
		// Sitio caído o bloqueado: solo marcamos la corrida para no reintentar en bucle.
		log.Warn("monitor: escaneo falló", "err", err)
		if err := w.Store.RecordRun(ctx, m, 0, "", nil, false, now); err != nil {
			log.Error("monitor: no se pudo marcar la corrida", "err", err)
		}
		return
	}
	prev, hadPrev, err := w.Store.PreviousScore(ctx, m.UserID, m.Host)
	if err != nil {
		log.Error("monitor: nota previa", "err", err)
		return
	}
	if msg, ok := BuildAlert(m, rep, prev, hadPrev); ok {
		if err := w.Mail.Send(ctx, msg); err != nil {
			// No guardamos la corrida: se reintenta en el siguiente ciclo y la alerta no se pierde.
			log.Error("monitor: email falló", "err", err)
			return
		}
	}
	fj, err := json.Marshal(rep.Findings)
	if err != nil {
		log.Error("monitor: serializar hallazgos", "err", err)
		return
	}
	if err := w.Store.RecordRun(ctx, m, rep.Score, rep.Grade, fj, true, now); err != nil {
		log.Error("monitor: guardar corrida", "err", err)
	}
}

// BuildAlert decide si hay que avisar: la nota bajó o el certificado vence en < 14 días (o ya venció).
func BuildAlert(m store.Monitor, rep *scanner.Report, prev int, hadPrev bool) (mailer.Message, bool) {
	var reasons []string
	if hadPrev && rep.Score < prev {
		reasons = append(reasons, fmt.Sprintf("La nota bajó de %d a %d (ahora %s).", prev, rep.Score, rep.Grade))
	}
	for _, f := range rep.Findings {
		if f.ID != "cert" {
			continue
		}
		switch {
		case f.DaysLeft != nil && *f.DaysLeft < CertWarnDays:
			reasons = append(reasons, fmt.Sprintf("El certificado vence en %d días.", *f.DaysLeft))
		case f.DaysLeft == nil && f.Severity == "high":
			reasons = append(reasons, "El certificado ya está vencido.")
		}
	}
	if len(reasons) == 0 {
		return mailer.Message{}, false
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Alerta de ShieldScan para %s\n\n", m.Host)
	for _, r := range reasons {
		b.WriteString("- " + r + "\n")
	}
	b.WriteString("\nProblemas actuales:\n")
	n := 0
	for _, f := range rep.Findings {
		if f.Severity == "high" || f.Severity == "medium" {
			fmt.Fprintf(&b, "- [%s] %s: %s\n", strings.ToUpper(f.Severity), f.Title, f.Detail)
			n++
		}
	}
	if n == 0 {
		b.WriteString("- Ninguno de severidad media o alta.\n")
	}
	b.WriteString("\nShieldScan · by FR · FRPROGRAMITY\n")
	return mailer.Message{To: m.AlertEmail, Subject: fmt.Sprintf("[ShieldScan] Alerta en %s", m.Host), Text: b.String()}, true
}
