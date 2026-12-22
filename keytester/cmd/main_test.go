package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, name, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestAnalyzeTwoTexts(t *testing.T) {
	a := writeFile(t, "a.txt", "hello world")
	b := writeFile(t, "b.txt", "the quick brown fox")
	var out, errb bytes.Buffer
	code := runAnalyze([]string{"-layout", "qwerty,workman", "-text", a + "," + b}, &out, &errb)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	s := out.String()
	for _, want := range []string{"a.txt", "b.txt", "Combined", "qwerty", "workman"} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q", want)
		}
	}
	// "hello world" is 10 letters and a space; the total counts the space.
	if !strings.Contains(s, "11 total keys (1 spaces)") {
		t.Errorf("unexpected keystroke count:\n%s", s)
	}
}

func TestAnalyzeErrors(t *testing.T) {
	var out, errb bytes.Buffer
	if code := runAnalyze(nil, &out, &errb); code != 2 {
		t.Errorf("no -text: exit %d, want 2", code)
	}
	if code := runAnalyze([]string{"-layout", "qwerty", "-text", "/nonexistent"}, &out, &errb); code != 1 {
		t.Errorf("missing file: exit %d, want 1", code)
	}
	f := writeFile(t, "t.txt", "abc")
	if code := runAnalyze([]string{"-text", f}, &out, &errb); code != 2 {
		t.Errorf("analyze without -layout: exit %d, want 2", code)
	}
	if code := runAnalyze([]string{"-layout", "bogus", "-text", f}, &out, &errb); code != 1 {
		t.Errorf("bad layout: exit %d, want 1", code)
	}
}

func TestAnalyzeSettings(t *testing.T) {
	f := writeFile(t, "t.txt", "a\u2019b")
	var out, errb bytes.Buffer
	if code := runAnalyze([]string{"-layout", "qwerty", "-settings", "compat", "-text", f}, &out, &errb); code != 0 {
		t.Fatalf("compat: exit %d: %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "1 characters ignored") { // the curly quote is skipped
		t.Errorf("compat should skip the curly quote:\n%s", out.String())
	}
	out.Reset()
	if code := runAnalyze([]string{"-layout", "qwerty", "-settings", "bogus", "-text", f}, &out, &errb); code != 2 {
		t.Errorf("bad settings: exit %d, want 2", code)
	}
}

func TestHeatFillMultiDocument(t *testing.T) {
	f := writeFile(t, "t.txt", "the quick brown fox")
	var out, errb bytes.Buffer
	if code := runAnalyze([]string{"-layout", "workman", "-format", "heatfill", "-text", f}, &out, &errb); code != 0 {
		t.Fatalf("one layout: exit %d: %s", code, errb.String())
	}
	if !strings.HasPrefix(out.String(), "name: workman\nlayout: workman\n") || strings.Contains(out.String(), "---") {
		t.Errorf("want a single YAML document, got:\n%s", out.String())
	}
	out.Reset()
	if code := runAnalyze([]string{"-layout", "qwerty,workman", "-format", "heatfill", "-text", f}, &out, &errb); code != 0 {
		t.Fatalf("two layouts: exit %d: %s", code, errb.String())
	}
	docs := strings.Split(out.String(), "---\n")
	if len(docs) != 2 || !strings.HasPrefix(docs[0], "name: qwerty\n") || !strings.HasPrefix(docs[1], "name: workman\n") {
		t.Errorf("want one document per layout, got:\n%s", out.String())
	}
}

func TestAnalyzeShowsStrain(t *testing.T) {
	f := writeFile(t, "t.txt", "the quick brown fox")
	var out, errb bytes.Buffer
	if code := runAnalyze([]string{"-layout", "qwerty,workman", "-text", f}, &out, &errb); code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "Avg key strain") {
		t.Error("strain row missing")
	}
}

func TestAnalyzeOneLayoutTable(t *testing.T) {
	f := writeFile(t, "t.txt", "the quick brown fox")
	var out, errb bytes.Buffer
	if code := runAnalyze([]string{"-layout", "workman", "-text", f}, &out, &errb); code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "workman") || strings.Contains(out.String(), "qwerty") || strings.Contains(out.String(), "* lowest") {
		t.Errorf("want a single-layout table:\n%s", out.String())
	}
}

func TestAnalyzeAllLayouts(t *testing.T) {
	f := writeFile(t, "t.txt", "the quick brown fox")
	var out, errb bytes.Buffer
	if code := runAnalyze([]string{"-layout", "all", "-format", "heatfill", "-text", f}, &out, &errb); code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	var got []string
	for _, line := range strings.Split(out.String(), "\n") {
		if name, ok := strings.CutPrefix(line, "name: "); ok {
			got = append(got, name)
		}
	}
	if want := "dvorak colemak norman workman qwerty"; strings.Join(got, " ") != want {
		t.Errorf("layouts %v, want %s", got, want)
	}
}
