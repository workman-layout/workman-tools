// Command keyimage renders keyboard layout images.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/workman-layout/workman-tools/keyimage/internal/keyboard"
	"github.com/workman-layout/workman-tools/keyimage/internal/layout"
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
	symbols := flag.String("symbols", "text", "modifier key labels: text or glyph")
	list := flag.Bool("list", false, "list keyboards and layouts")
	flag.Var(&overlays, "overlay", "overlay YAML file (repeatable)")
	flag.Parse()
	if flag.NFlag() == 0 {
		flag.Usage()
		return nil
	}

	if *list {
		fmt.Println("keyboards:", strings.Join(keyboard.List(), ", "))
		fmt.Println("layouts:  ", strings.Join(layout.List(), ", "))
		return nil
	}

	if *symbols != "glyph" && *symbols != "text" {
		return fmt.Errorf("-symbols must be glyph or text, got %q", *symbols)
	}
	kb, err := keyboard.Get(*kbName)
	if err != nil {
		return err
	}
	var ovs []*overlay.Overlay
	for _, n := range overlays {
		o, err := overlay.Load(n)
		if err != nil {
			return err
		}
		ovs = append(ovs, o)
	}
	res, err := overlay.Apply(ovs)
	if err != nil {
		return err
	}
	th := render.DefaultTheme()
	th.TextSymbols = *symbols == "text"
	if *font != "" {
		th.Font = *font
	}
	draw := func(name string) (string, error) {
		lay, err := layout.Get(name)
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

	if *layName == "" {
		return fmt.Errorf("-layout is required")
	}
	svg, err := draw(*layName)
	if err != nil {
		return err
	}
	if *out == "" || *out == "-" {
		fmt.Print(svg)
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		return err
	}
	return os.WriteFile(*out, []byte(svg), 0o644)
}
