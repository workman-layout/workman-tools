package report

import (
	"bytes"
	"flag"
	"os"
	"strings"
	"testing"

	"github.com/workman-layout/workman-tools/internal/keymodel"
	"github.com/workman-layout/workman-tools/internal/keymodel/settings"
	"github.com/workman-layout/workman-tools/keytester/internal/layout"
	"github.com/workman-layout/workman-tools/keytester/internal/metrics"
	"github.com/workman-layout/workman-tools/keytester/internal/sim"
)

var update = flag.Bool("update", false, "rewrite golden files")

const sample = "The quick brown fox jumps over the lazy dog. When the moon shone, we did not see them; maybe/perhaps?\n"

func columns(t *testing.T) []Column {
	t.Helper()
	b := keymodel.New(settings.Default())
	var ls []*layout.Layout
	for _, n := range []string{"qwerty", "dvorak", "colemak", "workman"} {
		l, err := layout.Builtin(n)
		if err != nil {
			t.Fatal(err)
		}
		ls = append(ls, l)
	}
	set := sim.CommonSet(ls...)
	var cols []Column
	for _, l := range ls {
		cols = append(cols, Column{Layout: l, Metrics: metrics.Compute(sim.Type(sample, set, l, b), b)})
	}
	return cols
}

func TestTableGolden(t *testing.T) {
	var buf bytes.Buffer
	Table(&buf, "sample.txt", columns(t), keymodel.New(settings.Default()))
	const golden = "testdata/table.golden"
	if *update {
		if err := os.WriteFile(golden, buf.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if buf.String() != string(want) {
		t.Errorf("output differs from %s (run with -update)\n%s", golden, buf.String())
	}
}

func TestTableStructure(t *testing.T) {
	var buf bytes.Buffer
	Table(&buf, "x", columns(t), keymodel.New(settings.Default()))
	out := buf.String()
	for _, s := range []string{"Finger travel (m)", "Same finger (SFU) %", "Same hand (SHU) %", "Middle columns %", "RightPinky %", "same-finger bigrams", "* lowest of the layouts compared"} {
		if !strings.Contains(out, s) {
			t.Errorf("missing %q", s)
		}
	}
	for _, label := range []string{"Finger travel (m)", "Middle columns %"} {
		for _, line := range strings.Split(out, "\n") {
			if strings.HasPrefix(line, label) && strings.Count(line, "*") != 1 {
				t.Errorf("%q: want one mark: %q", label, line)
			}
		}
	}
}

func TestTableEmpty(t *testing.T) {
	var buf bytes.Buffer
	Table(&buf, "x", nil, keymodel.New(settings.Default()))
	if buf.Len() != 0 {
		t.Error("expected no output")
	}
}

func TestSingleLayoutHasNoMarks(t *testing.T) {
	var buf bytes.Buffer
	Table(&buf, "x", columns(t)[:1], keymodel.New(settings.Default()))
	out := buf.String()
	if strings.Contains(out, "*") {
		t.Errorf("single layout should have no marks or footnote:\n%s", out)
	}
}
