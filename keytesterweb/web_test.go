package keytesterweb

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/workman-layout/workman-tools/internal/keygeom"
	"github.com/workman-layout/workman-tools/internal/keymodel"
	"github.com/workman-layout/workman-tools/internal/keymodel/settings"
	"github.com/workman-layout/workman-tools/internal/layout"
	"github.com/workman-layout/workman-tools/internal/metrics"
	"github.com/workman-layout/workman-tools/internal/sim"
)

func TestKeyboardEveryChoice(t *testing.T) {
	for _, kb := range keygeom.Names() {
		for _, l := range ListOptions(Defaults{}).Layouts {
			r, err := Keyboard(kb, l)
			if err != nil {
				t.Fatalf("%s/%s: %v", kb, l, err)
			}
			if !strings.Contains(r.SVG, `data-key="KeyF"`) {
				t.Errorf("%s/%s: no data-key on the F key", kb, l)
			}
			// Every character key shape in the SVG has chars, so the page can type it.
			if r.Keys["KeyQ"].Base == "" || r.Keys["Space"].Base != " " || r.Keys["Enter"].Base != "\n" {
				t.Errorf("%s/%s: bad key chars %+v", kb, l, r.Keys)
			}
		}
	}
}

func TestKeyboardChars(t *testing.T) {
	r, err := Keyboard("ansi", "workman")
	if err != nil {
		t.Fatal(err)
	}
	// On Workman, the QWERTY W position types D.
	if got := r.Keys["KeyW"]; got.Base != "d" || got.Shift != "D" {
		t.Errorf("KeyW = %+v, want d/D", got)
	}
}

func TestKeyboardFingersAndGrades(t *testing.T) {
	r, err := Keyboard("ansi", "workman")
	if err != nil {
		t.Fatal(err)
	}
	if r.Fingers["KeyA"] != 0 || r.Fingers["KeyF"] != 3 || r.Fingers["KeyJ"] != 4 || r.Fingers["Semicolon"] != 7 {
		t.Errorf("fingers: A=%d F=%d J=%d ;=%d", r.Fingers["KeyA"], r.Fingers["KeyF"], r.Fingers["KeyJ"], r.Fingers["Semicolon"])
	}
	if r.Grades["KeyD"] != 1 || r.Grades["KeyB"] != 5 {
		t.Errorf("grades: D=%v B=%v", r.Grades["KeyD"], r.Grades["KeyB"])
	}
	if _, ok := r.Grades["Digit1"]; ok {
		t.Error("the number row should be ungraded")
	}
}

func TestPageLayouts(t *testing.T) {
	got := ListOptions(Defaults{}).Layouts
	if !slices.Equal(got, []string{"dvorak", "colemak", "norman", "workman", "qwerty"}) {
		t.Errorf("layouts = %v", got)
	}
	if _, err := Keyboard("ansi", "workman-p"); err != nil {
		t.Errorf("workman-p should still work by name: %v", err)
	}
}

func TestKeyboardUnknown(t *testing.T) {
	if _, err := Keyboard("nope", "workman"); err == nil {
		t.Error("unknown keyboard: no error")
	}
	if _, err := Keyboard("ansi", "nope"); err == nil {
		t.Error("unknown layout: no error")
	}
}

// Metrics must agree with what `keytester analyze` computes for the same text.
func TestMetricsMatchesAnalyze(t *testing.T) {
	text := "The quick brown fox jumps over the lazy dog.\nHello, world!"
	got, err := Metrics(MetricsRequest{Text: text, Layout: "colemak", Keyboard: "ansi", Settings: "default"})
	if err != nil {
		t.Fatal(err)
	}
	cfg := settings.Default()
	l, _ := layout.Builtin("colemak")
	want := metrics.Stream(text, sim.CommonSet(l), l, keymodel.New(cfg))
	if got.Keystrokes != want.Keystrokes || got.Spaces != want.Spaces || got.Pairs != want.Pairs {
		t.Errorf("counts = %d/%d/%d, want %d/%d/%d", got.Keystrokes, got.Spaces, got.Pairs, want.Keystrokes, want.Spaces, want.Pairs)
	}
	if got.TotalKeys != want.TotalKeys() {
		t.Errorf("TotalKeys = %d, want %d", got.TotalKeys, want.TotalKeys())
	}
	if got.Stats[1].Name != "Same finger (SFU)" || got.Stats[1].Value != want.SFUPct() {
		t.Errorf("SFU stat = %+v, want %v", got.Stats[1], want.SFUPct())
	}
	if len(got.Fingers) == 0 {
		t.Errorf("fingers = %d", len(got.Fingers))
	}
	if got.Keys["KeyE"] == 0 && want.Keys["KeyE"] != 0 {
		t.Error("per-key counts missing")
	}
}

func TestMetricsEmptyText(t *testing.T) {
	r, err := Metrics(MetricsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if r.TotalKeys != 0 || r.Keys == nil || r.Bigrams == nil || r.SameFingerBigrams == nil {
		t.Errorf("empty text: %+v", r)
	}
	if _, err := json.Marshal(r); err != nil {
		t.Error(err)
	}
}

func TestMetricsErrors(t *testing.T) {
	for _, req := range []MetricsRequest{{Layout: "nope"}, {Keyboard: "nope"}, {Settings: "nope"}} {
		if _, err := Metrics(req); err == nil {
			t.Errorf("%+v: no error", req)
		}
	}
}

func TestHandler(t *testing.T) {
	srv := httptest.NewServer(Handler(Defaults{Layout: "dvorak"}))
	defer srv.Close()

	get := func(path string) (int, string) {
		res, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(b)
	}

	if code, body := get("/"); code != 200 || !strings.Contains(body, "keytester") {
		t.Errorf("GET /: %d", code)
	}
	if code, _ := get("/app.js"); code != 200 {
		t.Errorf("GET /app.js: %d", code)
	}
	code, body := get("/api/options")
	var o Options
	if code != 200 || json.Unmarshal([]byte(body), &o) != nil || o.Defaults.Layout != "dvorak" || o.Defaults.Keyboard != "ansi" {
		t.Errorf("options: %d %s", code, body)
	}
	if code, body := get("/api/keyboard?keyboard=iso&layout=qwerty"); code != 200 || !strings.Contains(body, "IntlBackslash") {
		t.Errorf("keyboard: %d", code)
	}
	if code, body := get("/api/keyboard?layout=nope"); code != 400 || !strings.Contains(body, "error") {
		t.Errorf("bad layout: %d %s", code, body)
	}

	post := func(body string) (int, string) {
		res, err := http.Post(srv.URL+"/api/metrics", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(b)
	}
	if code, body := post(`{"text":"hello world","layout":"qwerty"}`); code != 200 || !strings.Contains(body, `"totalKeys":11`) {
		t.Errorf("metrics: %d %s", code, body)
	}
	if code, _ := post(`{not json`); code != 400 {
		t.Errorf("bad json: %d", code)
	}
	if code, _ := post(`{"layout":"nope"}`); code != 400 {
		t.Errorf("bad layout: %d", code)
	}
	if res, err := http.Post(srv.URL+"/", "text/plain", nil); err != nil || res.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("POST /: %v %v", res.StatusCode, err)
	}
}

func TestServeStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	urls := make(chan string, 1)
	done := make(chan error, 1)
	go func() { done <- Serve(ctx, "127.0.0.1:0", Defaults{}, func(u string) { urls <- u }) }()
	url := <-urls
	res, err := http.Get(url + "api/options")
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("GET: %v", err)
	}
	res.Body.Close()
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Error(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Serve did not return")
	}
}

func TestServeBadAddr(t *testing.T) {
	if err := Serve(context.Background(), "not an address", Defaults{}, nil); err == nil {
		t.Error("no error for a bad address")
	}
}
