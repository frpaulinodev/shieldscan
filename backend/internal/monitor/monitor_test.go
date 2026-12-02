package monitor

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"shieldscan/internal/mailer"
	"shieldscan/internal/scanner"
	"shieldscan/internal/store"
)

type fakeStore struct {
	due      []store.Monitor
	prev     int
	hadPrev  bool
	runs     []bool // ok de cada RecordRun
	runScore []int
}

func (f *fakeStore) DueMonitors(context.Context, time.Time, int) ([]store.Monitor, error) {
	return f.due, nil
}
func (f *fakeStore) PreviousScore(context.Context, string, string) (int, bool, error) {
	return f.prev, f.hadPrev, nil
}
func (f *fakeStore) RecordRun(_ context.Context, _ store.Monitor, score int, _ string, _ []byte, ok bool, _ time.Time) error {
	f.runs = append(f.runs, ok)
	f.runScore = append(f.runScore, score)
	return nil
}

func days(n int) *int { return &n }

func report(score int, grade string, fs ...scanner.Finding) *scanner.Report {
	return &scanner.Report{Score: score, Grade: grade, Findings: fs}
}

func setup(st *fakeStore, rep *scanner.Report, scanErr error) (*Worker, *mailer.Mock) {
	mail := &mailer.Mock{}
	w := NewWorker(st, func(context.Context, string) (*scanner.Report, error) { return rep, scanErr }, mail)
	return w, mail
}

var mon = store.Monitor{ID: "m1", UserID: "u1", Host: "ejemplo.com", Frequency: "daily", AlertEmail: "dueno@ejemplo.com"}

func TestAlertOnScoreDrop(t *testing.T) {
	st := &fakeStore{due: []store.Monitor{mon}, prev: 90, hadPrev: true}
	w, mail := setup(st, report(70, "C", scanner.Finding{ID: "hdr", Title: "HSTS", Severity: "medium", Detail: "falta"}), nil)
	if n, err := w.RunOnce(context.Background()); err != nil || n != 1 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	sent := mail.Sent()
	if len(sent) != 1 || sent[0].To != "dueno@ejemplo.com" || !strings.Contains(sent[0].Text, "de 90 a 70") {
		t.Fatalf("sent=%+v", sent)
	}
	if len(st.runs) != 1 || !st.runs[0] || st.runScore[0] != 70 {
		t.Fatalf("runs=%v", st.runs)
	}
}

func TestNoAlertWhenScoreStableOrFirstRun(t *testing.T) {
	for _, tc := range []struct {
		name    string
		prev    int
		hadPrev bool
		score   int
	}{{"igual", 80, true, 80}, {"mejora", 70, true, 85}, {"primera vez", 0, false, 40}} {
		t.Run(tc.name, func(t *testing.T) {
			st := &fakeStore{due: []store.Monitor{mon}, prev: tc.prev, hadPrev: tc.hadPrev}
			w, mail := setup(st, report(tc.score, "B"), nil)
			if _, err := w.RunOnce(context.Background()); err != nil {
				t.Fatal(err)
			}
			if len(mail.Sent()) != 0 || len(st.runs) != 1 {
				t.Fatalf("sent=%v runs=%v", mail.Sent(), st.runs)
			}
		})
	}
}

func TestCertExpiry(t *testing.T) {
	for _, tc := range []struct {
		name  string
		f     scanner.Finding
		alert bool
		want  string
	}{
		{"13 días", scanner.Finding{ID: "cert", Severity: "medium", DaysLeft: days(13)}, true, "13 días"},
		{"14 días no avisa", scanner.Finding{ID: "cert", Severity: "medium", DaysLeft: days(14)}, false, ""},
		{"30 días", scanner.Finding{ID: "cert", Severity: "ok", DaysLeft: days(30)}, false, ""},
		{"vencido", scanner.Finding{ID: "cert", Severity: "high"}, true, "vencido"},
		{"otro hallazgo high", scanner.Finding{ID: "tls", Severity: "high"}, false, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			msg, ok := BuildAlert(mon, report(80, "B", tc.f), 80, true)
			if ok != tc.alert || (ok && !strings.Contains(msg.Text, tc.want)) {
				t.Fatalf("ok=%v msg=%q", ok, msg.Text)
			}
		})
	}
}

func TestScanErrorOnlyMarksRun(t *testing.T) {
	st := &fakeStore{due: []store.Monitor{mon}}
	w, mail := setup(st, nil, errors.New("el sitio no respondió"))
	if _, err := w.RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(mail.Sent()) != 0 || len(st.runs) != 1 || st.runs[0] {
		t.Fatalf("sent=%v runs=%v", mail.Sent(), st.runs)
	}
}

func TestMailFailureKeepsRunPending(t *testing.T) {
	st := &fakeStore{due: []store.Monitor{mon}, prev: 90, hadPrev: true}
	w, mail := setup(st, report(50, "D"), nil)
	mail.Err = errors.New("proveedor caído")
	if _, err := w.RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(st.runs) != 0 {
		t.Fatalf("no debe guardar la corrida si el email falla: %v", st.runs)
	}
}

func TestRunStopsOnCancel(t *testing.T) {
	st := &fakeStore{}
	w, _ := setup(st, report(100, "A"), nil)
	w.Interval = time.Hour
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { w.Run(ctx); close(done) }()
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Run no terminó al cancelar")
	}
}
