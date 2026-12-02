package billing

import (
	"context"
	"log/slog"
	"time"

	"shieldscan/internal/mailer"
)

// TrialStore es lo que el aviso de fin de prueba necesita de la base de datos.
type TrialStore interface {
	// TrialsEnding devuelve cuentas gratis cuya prueba termina antes de `before`, sin aviso enviado.
	TrialsEnding(ctx context.Context, now, before time.Time) ([]Account, error)
	MarkTrialNotified(ctx context.Context, userID string, now time.Time) error
}

// NotifyTrials envía el email de aviso 2 días antes de que termine la prueba (una vez por usuario).
// Devuelve cuántos avisos se enviaron.
func NotifyTrials(ctx context.Context, st TrialStore, mail mailer.Sender, now time.Time) (int, error) {
	list, err := st.TrialsEnding(ctx, now, now.Add(TrialWarnBefore))
	if err != nil {
		return 0, err
	}
	sent := 0
	for _, a := range list {
		err := mail.Send(ctx, mailer.Message{
			To:      a.Email,
			Subject: "Tu prueba de ShieldScan Pro termina en 2 días",
			Text: "Hola,\n\nTu prueba gratis de Pro termina el " + a.TrialEndsAt.Format("2006-01-02") +
				". Para conservar escaneos ilimitados, historial, PDF y monitores, elige un plan en " +
				"Precios. Si no haces nada, tu cuenta pasa al plan Gratis sin ningún cobro.\n\n" +
				"ShieldScan · by FR · FRPROGRAMITY\n",
		})
		if err != nil {
			slog.Error("aviso de prueba falló", "user", a.ID, "err", err)
			continue // se reintenta en la siguiente vuelta
		}
		if err := st.MarkTrialNotified(ctx, a.ID, now); err != nil {
			slog.Error("no se pudo marcar el aviso", "user", a.ID, "err", err)
			continue
		}
		sent++
	}
	return sent, nil
}

// RunTrialNotifier ejecuta NotifyTrials cada hora hasta que ctx termine.
func RunTrialNotifier(ctx context.Context, st TrialStore, mail mailer.Sender) {
	t := time.NewTicker(time.Hour)
	defer t.Stop()
	for {
		if n, err := NotifyTrials(ctx, st, mail, time.Now()); err != nil {
			slog.Error("avisos de prueba", "err", err)
		} else if n > 0 {
			slog.Info("avisos de fin de prueba enviados", "n", n)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
