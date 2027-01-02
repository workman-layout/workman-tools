package main

import (
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/workman-layout/workman-tools/internal/corpus"
	"github.com/workman-layout/workman-tools/internal/keymodel"
	"github.com/workman-layout/workman-tools/internal/keymodel/settings"
	"github.com/workman-layout/workman-tools/internal/layout"
	"github.com/workman-layout/workman-tools/internal/metrics"
	"github.com/workman-layout/workman-tools/internal/report"
	"github.com/workman-layout/workman-tools/internal/sim"
)

// allLayouts is what -layout all expands to. workman-p is left out (it is still available by name).
var allLayouts = []string{"dvorak", "colemak", "norman", "workman", "qwerty"}

// runAnalyze analyzes one or more layouts and prints a table (layouts side by side)
// or heatfill overlays (one YAML document per layout).
func runAnalyze(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(stderr)
	layoutFlag := fs.String("layout", "", "comma-separated built-in layout names, or all for every built-in layout except workman-p")
	textsFlag := fs.String("text", "", "comma-separated text files to analyze")
	settingsFlag := fs.String("settings", "default", "tester settings: default, or compat (the old applet's model)")
	keyboardFlag := fs.String("keyboard", "", "physical keyboard: ansi, iso, applet, or ortho (default: the settings' own)")
	formatFlag := fs.String("format", "table", "output format: table, or heatfill (keyimage overlay of per-key usage; all texts combined; one YAML document per layout)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *layoutFlag == "" {
		fmt.Fprintln(stderr, "keytester: analyze needs -layout NAME[,NAME...]")
		return 2
	}
	if *formatFlag != "table" && *formatFlag != "heatfill" {
		fmt.Fprintf(stderr, "keytester: unknown -format %q (want table or heatfill)\n", *formatFlag)
		return 2
	}
	in, code := load(*layoutFlag, *textsFlag, *settingsFlag, *keyboardFlag, stderr)
	if in == nil {
		return code
	}
	if *formatFlag == "table" {
		return in.tables(stdout)
	}
	total, ok := in.compute(nil)
	if !ok {
		return 1
	}
	for i, l := range in.layouts {
		if i > 0 {
			fmt.Fprintln(stdout, "---")
		}
		// Each layout is scaled to its own busiest key.
		max := math.Ceil(report.MaxKeyPct(total[i])*10) / 10
		report.HeatFill(stdout, l.Name, total[i], in.board, max)
	}
	return 0
}

// inputs is what analyze needs: the layouts, the settings' board,
// and the texts to type.
type inputs struct {
	layouts []*layout.Layout
	board   *keymodel.Board
	set     map[rune]bool
	paths   []string
	stderr  io.Writer
	unwrap  bool // undo hard line wrapping (settings.Unwrap)
}

// load parses the common flags. It returns nil and an exit code on failure.
func load(layoutsArg, textsArg, settingsArg, keyboardArg string, stderr io.Writer) (*inputs, int) {
	if textsArg == "" {
		fmt.Fprintln(stderr, "keytester: needs -text FILE[,FILE...]")
		return nil, 2
	}
	cfg, err := settings.Builtin(settingsArg)
	if err != nil {
		fmt.Fprintln(stderr, "keytester:", err)
		return nil, 2
	}
	if keyboardArg != "" {
		if cfg, err = cfg.WithKeyboard(keyboardArg); err != nil {
			fmt.Fprintln(stderr, "keytester:", err)
			return nil, 2
		}
	}
	in := &inputs{stderr: stderr, unwrap: cfg.Unwrap}
	names := strings.Split(layoutsArg, ",")
	if strings.TrimSpace(layoutsArg) == "all" {
		names = allLayouts
	}
	for _, a := range names {
		l, err := layout.Builtin(strings.TrimSpace(a))
		if err != nil {
			fmt.Fprintln(stderr, "keytester:", err)
			return nil, 1
		}
		in.layouts = append(in.layouts, l)
	}
	for _, p := range strings.Split(textsArg, ",") {
		in.paths = append(in.paths, strings.TrimSpace(p))
	}
	in.set = sim.CommonSet(in.layouts...)
	in.board = keymodel.New(cfg)
	return in, 0
}

// compute types every text on every layout and returns the combined metrics per
// layout. If each is not nil, it is called with the file path and the metrics
// of each layout for that text.
func (in *inputs) compute(each func(path string, cols []report.Column)) ([]metrics.Metrics, bool) {
	total := make([]metrics.Metrics, len(in.layouts))
	for _, p := range in.paths {
		data, err := os.ReadFile(p)
		if err != nil {
			fmt.Fprintln(in.stderr, "keytester:", err)
			return nil, false
		}
		body := string(data)
		if in.unwrap {
			body = corpus.Unwrap(body)
		}
		cols := make([]report.Column, len(in.layouts))
		for i, l := range in.layouts {
			m := metrics.Stream(body, in.set, l, in.board)
			total[i].Add(m)
			cols[i] = report.Column{Layout: l, Metrics: m}
		}
		if each != nil {
			each(p, cols)
		}
	}
	return total, true
}

// tables prints one table per text, plus a combined one for several texts.
func (in *inputs) tables(stdout io.Writer) int {
	total, ok := in.compute(func(p string, cols []report.Column) {
		report.Table(stdout, filepath.Base(p), cols, in.board)
	})
	if !ok {
		return 1
	}
	if len(in.paths) > 1 {
		cols := make([]report.Column, len(in.layouts))
		for i, l := range in.layouts {
			cols[i] = report.Column{Layout: l, Metrics: total[i]}
		}
		report.Table(stdout, "Combined", cols, in.board)
	}
	return 0
}
