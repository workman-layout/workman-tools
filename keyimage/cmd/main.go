// Command keyimage renders keyboard layout images.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/workman-layout/workman-tools/internal/charmap"
	"github.com/workman-layout/workman-tools/internal/keygeom"
	"github.com/workman-layout/workman-tools/internal/keymodel"
	"github.com/workman-layout/workman-tools/internal/keymodel/settings"
	"github.com/workman-layout/workman-tools/keyimage/internal/labels"
	"github.com/workman-layout/workman-tools/keyimage/internal/overlay"
	"github.com/workman-layout/workman-tools/keyimage/internal/render"
)

type multi []string

func (m *multi) String() string     { return strings.Join(*m, ",") }
func (m *multi) Set(v string) error { *m = append(*m, v); return nil }

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "keyimage:", err)
		os.Exit(1)
	}
}

func run() error {
	var overlays multi
	kbName := flag.String("keyboard", "ansi", "keyboard name")
	layName := flag.String("layout", "", "layout name")
	font := flag.String("font", "", "CSS font-family (overrides the layout's font)")
	out := flag.String("o", "", "output file (default: stdout)")
	outDir := flag.String("outdir", "", "output directory: draw each overlay document on its own, to <dir>/<name>.svg (name is the overlay's name field; its layout field overrides -layout)")
	symbols := flag.String("symbols", "text", "modifier key labels: text or glyph")
	debug := flag.Bool("debug", false, "draw key IDs, geometry, and missing labels")
	setName := flag.String("settings", "default", "keymodel settings for -debug hit targets: default or compat")
	list := flag.Bool("list", false, "list keyboards and layouts")
	flag.Var(&overlays, "overlay", "overlay YAML file (repeatable)")
	flag.Parse()
	if flag.NFlag() == 0 {
		flag.Usage()
		return nil
	}

	if *list {
		fmt.Println("keyboards:", strings.Join(keygeom.Names(), ", "))
		fmt.Println("layouts:  ", strings.Join(charmap.List(), ", "))
		return nil
	}

	if *symbols != "glyph" && *symbols != "text" {
		return fmt.Errorf("-symbols must be glyph or text, got %q", *symbols)
	}
	kb, err := keygeom.Get(*kbName)
	if err != nil {
		return err
	}
	var ovs []*overlay.Overlay
	for _, n := range overlays {
		o, err := overlay.Load(n)
		if err != nil {
			return err
		}
		ovs = append(ovs, o...)
	}
	if *outDir != "" && *out != "" {
		return fmt.Errorf("-o and -outdir cannot be used together")
	}
	th := render.DefaultTheme()
	th.TextSymbols = *symbols == "text"
	th.Debug = *debug
	if *debug {
		hits, err := hitBoard(*setName, kb.Name)
		if err != nil {
			return err
		}
		th.Hits = hits
	}
	if *font != "" {
		th.Font = *font
	}
	draw := func(name string, ovs []*overlay.Overlay) (string, error) {
		res, err := overlay.Apply(ovs)
		if err != nil {
			return "", err
		}
		lay, err := labels.Get(name)
		if err != nil {
			return "", err
		}
		if th.TextSymbols {
			lay.UseTextSymbols()
		}
		if kb.Name == "ansi" {
			lay.UseLongModifiers()
		} else if th.TextSymbols {
			lay.Symbols["Backspace"] = "del"
		}
		return render.SVG(kb, lay, res, th), nil
	}

	if *outDir != "" {
		if len(ovs) == 0 {
			return fmt.Errorf("-outdir needs at least one -overlay")
		}
		for _, o := range ovs {
			if o.Name == "" || o.Name != filepath.Base(o.Name) {
				return fmt.Errorf("-outdir: overlay name %q cannot be used as a file name", o.Name)
			}
			name := o.Layout
			if name == "" {
				name = *layName
			}
			if name == "" {
				return fmt.Errorf("overlay %q has no layout field and -layout is not set", o.Name)
			}
			svg, err := draw(name, []*overlay.Overlay{o})
			if err != nil {
				return err
			}
			if err := writeFile(filepath.Join(*outDir, o.Name+".svg"), svg); err != nil {
				return err
			}
		}
		return nil
	}

	if *layName == "" {
		return fmt.Errorf("-layout is required")
	}
	svg, err := draw(*layName, ovs)
	if err != nil {
		return err
	}
	if *out == "" || *out == "-" {
		fmt.Print(svg)
		return nil
	}
	return writeFile(*out, svg)
}

func writeFile(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}

// hitBoard is the typing model for the named physical keyboard, or nil when
// keymodel does not model it (the ortho board).
func hitBoard(settingsName, keyboardName string) (*keymodel.Board, error) {
	s, err := settings.Builtin(settingsName)
	if err != nil {
		return nil, err
	}
	switch keyboardName {
	case "ansi":
		s.Keyboard = settings.KeyboardANSI
	case "iso":
		s.Keyboard = settings.KeyboardISO
	case "applet":
		s.Keyboard = settings.KeyboardApplet
	default:
		return nil, nil
	}
	return keymodel.New(s), nil
}
