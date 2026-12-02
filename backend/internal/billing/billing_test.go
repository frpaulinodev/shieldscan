package billing

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"shieldscan/internal/mailer"
)

var t0 = time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)

func TestLimitsFor(t *testing.T) {
	tests := []struct {
		plan string
		want Limits
	}{
		{PlanFree, Limits{DailyScans: 3}},
		{"", Limits{DailyScans: 3}},
		{"raro", Limits{DailyScans: 3}},
		{PlanPro, Limits{Monitors: 3, PDF: true}},
		{PlanAgency, Limits{Monitors: 25, DailyMonitor: true, PDF: true, Brand: true, APIKey: true}},
	}
	for _, tc := range tests {
		if got := LimitsFor(tc.plan); got != tc.want {
			t.Errorf("%q: %+v != %+v", tc.plan, got, tc.want)
		}
	}
}

func TestEffectivePlan(t *testing.T) {
	future, past := t0.Add(time.Hour), t0.Add(-time.Hour)
	tests := []struct {
		a    Account
		want string
	}{
		{Account{Plan: PlanFree, TrialEndsAt: &future}, PlanPro},
		{Account{Plan: "", TrialEndsAt: &future}, PlanPro},
		{Account{Plan: PlanFree, TrialEndsAt: &past}, PlanFree},
		{Account{Plan: ""}, PlanFree},
		{Account{Plan: PlanAgency, TrialEndsAt: &future}, PlanAgency},
		{Account{Plan: PlanPro}, PlanPro},
	}
	for i, tc := range tests {
		if got := tc.a.EffectivePlan(t0); got != tc.want {
			t.Errorf("caso %d: %s != %s", i, got, tc.want)
		}
	}
}

func TestEntitledYGrantedPlan(t *testing.T) {
	for _, s := range []string{"active", "trialing", "past_due"} {
		if !Entitled(s) {
			t.Errorf("%s debe dar acceso", s)
		}
	}
	for _, s := range []string{"canceled", "unpaid", "incomplete", ""} {
		if Entitled(s) {
			t.Errorf("%s no debe dar acceso", s)
		}
	}
	if (Subscription{Status: "active", Plan: PlanPro}).GrantedPlan() != PlanPro {
		t.Error("active+pro")
	}
	if (Subscription{Status: "canceled", Plan: PlanPro}).GrantedPlan() != PlanFree {
		t.Error("canceled")
	}
	if (Subscription{Status: "active", Plan: "otro"}).GrantedPlan() != PlanFree {
		t.Error("plan desconocido")
	}
}

// --- Stripe ---

func newTestStripe(t *testing.T, h http.HandlerFunc) *Stripe {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	s, err := NewStripe(StripeConfig{
		SecretKey: "sk_test_x", PriceProMonth: "price_pm", PriceProYear: "price_py", PriceAgency: "price_ag",
		SuccessURL: "https://app/ok", CancelURL: "https://app/no", ReturnURL: "https://app/back", BaseURL: srv.URL,
	})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestNewStripe(t *testing.T) {
	if _, err := NewStripe(StripeConfig{}); !errors.Is(err, ErrNotConfigured) {
		t.Errorf("sin clave: %v", err)
	}
	if _, err := NewStripe(StripeConfig{SecretKey: "sk_live_abc"}); err == nil {
		t.Error("clave live debe rechazarse")
	}
	if _, err := NewStripe(StripeConfig{SecretKey: "sk_live_abc", AllowLive: true}); err != nil {
		t.Errorf("live autorizada: %v", err)
	}
	s, _ := NewStripe(StripeConfig{SecretKey: "sk_test_a"})
	if s.cfg.BaseURL != "https://api.stripe.com" {
		t.Error("BaseURL por defecto")
	}
}

func TestPriceFor(t *testing.T) {
	s := newTestStripe(t, nil)
	ok := []struct{ plan, iv, want string }{
		{PlanPro, "month", "price_pm"}, {PlanPro, "", "price_pm"}, {PlanPro, "year", "price_py"}, {PlanAgency, "month", "price_ag"},
	}
	for _, c := range ok {
		if got, err := s.PriceFor(c.plan, c.iv); err != nil || got != c.want {
			t.Errorf("%v: %q %v", c, got, err)
		}
	}
	if _, err := s.PriceFor(PlanAgency, "year"); err == nil {
		t.Error("agency anual no existe")
	}
	if _, err := s.PriceFor("free", "month"); err == nil {
		t.Error("free no se compra")
	}
	s.cfg.PriceProMonth = ""
	if _, err := s.PriceFor(PlanPro, "month"); !errors.Is(err, ErrNotConfigured) {
		t.Errorf("sin precio: %v", err)
	}
}

func TestCreateCheckout(t *testing.T) {
	var form map[string]string
	var auth string
	s := newTestStripe(t, func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		form = map[string]string{}
		for k := range r.PostForm {
			form[k] = r.PostForm.Get(k)
		}
		auth = r.Header.Get("Authorization")
		_ = json.NewEncoder(w).Encode(map[string]string{"url": "https://checkout/x"})
	})
	u, err := s.CreateCheckout(context.Background(), Account{ID: "u1", Email: "a@b.c"}, PlanPro, "year")
	if err != nil || u != "https://checkout/x" {
		t.Fatalf("%q %v", u, err)
	}
	if auth != "Bearer sk_test_x" || form["line_items[0][price]"] != "price_py" ||
		form["client_reference_id"] != "u1" || form["customer_email"] != "a@b.c" || form["metadata[plan]"] != PlanPro {
		t.Errorf("formulario inesperado: %v %s", form, auth)
	}
	if _, err := s.CreateCheckout(context.Background(), Account{ID: "u1", CustomerID: "cus_1"}, PlanPro, "month"); err != nil {
		t.Fatal(err)
	}
	if form["customer"] != "cus_1" || form["customer_email"] != "" {
		t.Errorf("cliente: %v", form)
	}
	if _, err := s.CreateCheckout(context.Background(), Account{}, "free", "month"); err == nil {
		t.Error("plan inválido")
	}
}

func TestCreatePortalYErrores(t *testing.T) {
	s := newTestStripe(t, func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.PostForm.Get("customer") == "bad" {
			w.WriteHeader(400)
			_, _ = w.Write([]byte(`{"error":{"message":"no such customer"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"url":"https://portal/x"}`))
	})
	if u, err := s.CreatePortal(context.Background(), "cus_1"); err != nil || u != "https://portal/x" {
		t.Fatalf("%q %v", u, err)
	}
	if _, err := s.CreatePortal(context.Background(), ""); err == nil {
		t.Error("sin cliente")
	}
	if _, err := s.CreatePortal(context.Background(), "bad"); err == nil || !strings.Contains(err.Error(), "no such customer") {
		t.Errorf("error de Stripe: %v", err)
	}
	s.cfg.BaseURL = "http://127.0.0.1:1"
	if _, err := s.CreatePortal(context.Background(), "cus_1"); err == nil {
		t.Error("red caída")
	}
	s.cfg.BaseURL = "://bad"
	if _, err := s.CreatePortal(context.Background(), "cus_1"); err == nil {
		t.Error("URL inválida")
	}
}

// --- Webhooks ---

type fakeStore struct {
	mu        sync.Mutex
	seen      map[string]bool
	subs      []Subscription
	customers map[string]string
	accounts  map[string]Account
	beginErr  error
	upsertErr error
	forgot    []string
}

func newFake() *fakeStore {
	return &fakeStore{seen: map[string]bool{}, customers: map[string]string{"cus_1": "u1"},
		accounts: map[string]Account{"u1": {ID: "u1", Email: "u1@x.com"}}}
}

func (f *fakeStore) BeginEvent(_ context.Context, id, _ string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.beginErr != nil {
		return false, f.beginErr
	}
	if f.seen[id] {
		return false, nil
	}
	f.seen[id] = true
	return true, nil
}

func (f *fakeStore) ForgetEvent(_ context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.seen, id)
	f.forgot = append(f.forgot, id)
	return nil
}

func (f *fakeStore) UserIDByCustomer(_ context.Context, c string) (string, error) {
	if u, ok := f.customers[c]; ok {
		return u, nil
	}
	return "", errors.New("cliente desconocido")
}

func (f *fakeStore) UpsertSubscription(_ context.Context, s Subscription) error {
	if f.upsertErr != nil {
		return f.upsertErr
	}
	f.subs = append(f.subs, s)
	return nil
}

func (f *fakeStore) AccountByID(_ context.Context, id string) (Account, error) {
	if a, ok := f.accounts[id]; ok {
		return a, nil
	}
	return Account{}, errors.New("sin cuenta")
}

const secret = "whsec_test"

func send(w *Webhook, body string) error {
	return w.Handle(context.Background(), []byte(body), SignPayload([]byte(body), secret, t0))
}

func newHook(f *fakeStore) (*Webhook, *mailer.Mock) {
	m := &mailer.Mock{}
	return &Webhook{Secret: secret, Store: f, Mail: m, Now: func() time.Time { return t0 }}, m
}

func TestVerifySignature(t *testing.T) {
	p := []byte(`{"a":1}`)
	good := SignPayload(p, secret, t0)
	if err := VerifySignature(p, good, secret, t0); err != nil {
		t.Fatal(err)
	}
	tests := map[string]struct {
		payload []byte
		header  string
		secret  string
		now     time.Time
	}{
		"payload alterado": {[]byte(`{"a":2}`), good, secret, t0},
		"secreto distinto": {p, good, "otro", t0},
		"sin secreto":      {p, good, "", t0},
		"vacía":            {p, "", secret, t0},
		"basura":           {p, "xx,yy", secret, t0},
		"t no numérico":    {p, "t=abc,v1=00", secret, t0},
		"sin v1":           {p, "t=1", secret, t0},
		"muy vieja":        {p, good, secret, t0.Add(10 * time.Minute)},
		"del futuro":       {p, good, secret, t0.Add(-10 * time.Minute)},
	}
	for n, tc := range tests {
		if err := VerifySignature(tc.payload, tc.header, tc.secret, tc.now); !errors.Is(err, ErrBadSignature) {
			t.Errorf("%s: %v", n, err)
		}
	}
	if err := VerifySignature(p, good+",v1=deadbeef", secret, t0); err != nil {
		t.Error(err)
	}
}

func TestWebhookCheckoutCompleted(t *testing.T) {
	f := newFake()
	w, _ := newHook(f)
	body := `{"id":"evt_1","type":"checkout.session.completed","data":{"object":{"customer":"cus_1","subscription":"sub_1","client_reference_id":"u1","metadata":{"plan":"pro"}}}}`
	if err := send(w, body); err != nil {
		t.Fatal(err)
	}
	if len(f.subs) != 1 || f.subs[0].UserID != "u1" || f.subs[0].Plan != PlanPro || f.subs[0].GrantedPlan() != PlanPro {
		t.Fatalf("%+v", f.subs)
	}
	if err := send(w, body); err != nil || len(f.subs) != 1 {
		t.Errorf("duplicado: %v %d", err, len(f.subs))
	}
	if err := send(w, `{"id":"evt_2","type":"checkout.session.completed","data":{"object":{"client_reference_id":"u1"}}}`); err != nil || len(f.subs) != 1 {
		t.Errorf("pago único: %v", err)
	}
}

func TestWebhookSubscriptionUpdatedDeleted(t *testing.T) {
	f := newFake()
	w, _ := newHook(f)
	upd := `{"id":"evt_u","type":"customer.subscription.updated","data":{"object":{"id":"sub_1","customer":"cus_1","status":"past_due","current_period_end":1800000000,"metadata":{"plan":"agency"}}}}`
	if err := send(w, upd); err != nil {
		t.Fatal(err)
	}
	s := f.subs[0]
	if s.UserID != "u1" || s.Status != "past_due" || s.PeriodEnd == nil || s.GrantedPlan() != PlanAgency {
		t.Fatalf("%+v", s)
	}
	del := `{"id":"evt_d","type":"customer.subscription.deleted","data":{"object":{"id":"sub_1","customer":"cus_1","status":"active","metadata":{"user_id":"u1","plan":"agency"}}}}`
	if err := send(w, del); err != nil {
		t.Fatal(err)
	}
	if s := f.subs[1]; s.Status != "canceled" || s.GrantedPlan() != PlanFree {
		t.Fatalf("%+v", s)
	}
	bad := `{"id":"evt_x","type":"customer.subscription.updated","data":{"object":{"customer":"cus_zzz"}}}`
	if err := send(w, bad); err == nil {
		t.Error("debe fallar")
	}
	if len(f.forgot) != 1 || f.seen["evt_x"] {
		t.Errorf("no se olvidó el evento: %v", f.forgot)
	}
}

func TestWebhookPaymentFailed(t *testing.T) {
	f := newFake()
	w, m := newHook(f)
	body := `{"id":"evt_p","type":"invoice.payment_failed","data":{"object":{"customer":"cus_1"}}}`
	if err := send(w, body); err != nil {
		t.Fatal(err)
	}
	if got := m.Sent(); len(got) != 1 || got[0].To != "u1@x.com" {
		t.Fatalf("%+v", got)
	}
	w.Mail = nil
	if err := send(w, `{"id":"evt_p2","type":"invoice.payment_failed","data":{"object":{"customer":"cus_1"}}}`); err != nil {
		t.Error(err)
	}
	if err := send(w, `{"id":"evt_p3","type":"invoice.payment_failed","data":{"object":{"customer":"nadie"}}}`); err == nil {
		t.Error("cliente desconocido")
	}
	f.customers["cus_2"] = "u2"
	if err := send(w, `{"id":"evt_p4","type":"invoice.payment_failed","data":{"object":{"customer":"cus_2"}}}`); err == nil {
		t.Error("cuenta inexistente")
	}
}

func TestWebhookErrores(t *testing.T) {
	f := newFake()
	w, _ := newHook(f)
	if err := w.Handle(context.Background(), []byte(`{}`), "t=1,v1=00"); !errors.Is(err, ErrBadSignature) {
		t.Errorf("firma: %v", err)
	}
	if err := send(w, `no-json`); err == nil {
		t.Error("json roto")
	}
	if err := send(w, `{"type":"x"}`); err == nil {
		t.Error("sin id")
	}
	if err := send(w, `{"id":"e1","type":"x","data":{"object":"texto"}}`); err == nil {
		t.Error("objeto ilegible")
	}
	if err := send(w, `{"id":"e2","type":"otro.evento","data":{"object":{}}}`); err != nil {
		t.Error(err)
	}
	f.beginErr = errors.New("db caída")
	if err := send(w, `{"id":"e3","type":"x","data":{"object":{}}}`); err == nil {
		t.Error("begin")
	}
	f.beginErr = nil
	f.upsertErr = errors.New("db")
	ev := `{"id":"e4","type":"checkout.session.completed","data":{"object":{"client_reference_id":"u1","subscription":"s"}}}`
	if err := send(w, ev); err == nil {
		t.Error("upsert")
	}
	f.upsertErr = nil
	if err := send(w, ev); err != nil || len(f.subs) != 1 {
		t.Errorf("reintento: %v %d", err, len(f.subs))
	}
	w2 := &Webhook{Secret: secret, Store: f}
	b := `{"id":"e5","type":"otro","data":{"object":{}}}`
	if err := w2.Handle(context.Background(), []byte(b), SignPayload([]byte(b), secret, time.Now())); err != nil {
		t.Error(err)
	}
}

// --- Prueba gratis ---

type fakeTrials struct {
	list      []Account
	err       error
	markErr   error
	marked    []string
	gotBefore time.Time
}

func (f *fakeTrials) TrialsEnding(_ context.Context, _, before time.Time) ([]Account, error) {
	f.gotBefore = before
	return f.list, f.err
}

func (f *fakeTrials) MarkTrialNotified(_ context.Context, id string, _ time.Time) error {
	if f.markErr != nil {
		return f.markErr
	}
	f.marked = append(f.marked, id)
	return nil
}

func TestNotifyTrials(t *testing.T) {
	end := t0.Add(40 * time.Hour)
	f := &fakeTrials{list: []Account{{ID: "a", Email: "a@x.com", TrialEndsAt: &end}, {ID: "b", Email: "b@x.com", TrialEndsAt: &end}}}
	m := &mailer.Mock{}
	n, err := NotifyTrials(context.Background(), f, m, t0)
	if err != nil || n != 2 || len(m.Sent()) != 2 || len(f.marked) != 2 {
		t.Fatalf("%d %v %v", n, err, f.marked)
	}
	if !f.gotBefore.Equal(t0.Add(TrialWarnBefore)) {
		t.Error("ventana de aviso")
	}
	if !strings.Contains(m.Sent()[0].Text, "FRPROGRAMITY") {
		t.Error("crédito")
	}
	f.marked = nil
	bad := &mailer.Mock{Err: errors.New("smtp")}
	if n, _ := NotifyTrials(context.Background(), f, bad, t0); n != 0 || len(f.marked) != 0 {
		t.Error("no debe marcar si el email falla")
	}
	f.markErr = errors.New("db")
	if n, _ := NotifyTrials(context.Background(), f, m, t0); n != 0 {
		t.Error("marca fallida")
	}
	f.err = errors.New("db")
	if _, err := NotifyTrials(context.Background(), f, m, t0); err == nil {
		t.Error("listar")
	}
}

func TestRunTrialNotifierTermina(t *testing.T) {
	end := time.Now().Add(time.Hour)
	f := &fakeTrials{list: []Account{{ID: "a", Email: "a@x.com", TrialEndsAt: &end}}}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { RunTrialNotifier(ctx, f, &mailer.Mock{}); close(done) }()
	time.Sleep(100 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("no terminó")
	}
	g := &fakeTrials{err: errors.New("db")}
	ctx2, cancel2 := context.WithCancel(context.Background())
	cancel2()
	RunTrialNotifier(ctx2, g, &mailer.Mock{})
}
