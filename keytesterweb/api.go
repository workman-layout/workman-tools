package keytesterweb

import (
	"slices"
	"strings"
	"sync"

	"github.com/workman-layout/workman-tools/internal/charmap"
	"github.com/workman-layout/workman-tools/internal/corpus"
	"github.com/workman-layout/workman-tools/internal/grades"
	"github.com/workman-layout/workman-tools/internal/keygeom"
	"github.com/workman-layout/workman-tools/internal/keymodel"
	"github.com/workman-layout/workman-tools/internal/keymodel/fingers"
	"github.com/workman-layout/workman-tools/internal/keymodel/settings"
	"github.com/workman-layout/workman-tools/internal/labels"
	"github.com/workman-layout/workman-tools/internal/layout"
	"github.com/workman-layout/workman-tools/internal/metrics"
	"github.com/workman-layout/workman-tools/internal/render"
	"github.com/workman-layout/workman-tools/internal/sim"
)

// Defaults are the choices the page starts with.
type Defaults struct {
	Keyboard string `json:"keyboard"`
	Layout   string `json:"layout"`
	Settings string `json:"settings"`
}

// DefaultChoices are used for any empty field.
var DefaultChoices = Defaults{Keyboard: "ansi", Layout: "workman", Settings: "default"}

// withDefaults fills in empty fields.
func (d Defaults) withDefaults() Defaults {
	if d.Keyboard == "" {
		d.Keyboard = DefaultChoices.Keyboard
	}
	if d.Layout == "" {
		d.Layout = DefaultChoices.Layout
	}
	if d.Settings == "" {
		d.Settings = DefaultChoices.Settings
	}
	return d
}

// Options lists what the page can choose from.
type Options struct {
	Keyboards []string `json:"keyboards"`
	Layouts   []string `json:"layouts"`
	Defaults  Defaults `json:"defaults"`
}

// hiddenLayouts are built-in layouts the page does not offer (they still work by name).
var hiddenLayouts = []string{"workman-p"}

// layoutOrder is the order the page lists layouts in. Any other layout follows, alphabetically.
var layoutOrder = []string{"dvorak", "colemak", "norman", "workman", "qwerty"}

// pageLayouts are the layouts the page offers, in display order.
func pageLayouts() []string {
	var rest []string
	for _, n := range charmap.List() { // alphabetical
		if !slices.Contains(hiddenLayouts, n) && !slices.Contains(layoutOrder, n) {
			rest = append(rest, n)
		}
	}
	var out []string
	for _, n := range layoutOrder {
		if slices.Contains(charmap.List(), n) {
			out = append(out, n)
		}
	}
	return append(out, rest...)
}

// ListOptions returns the choices, with d as the starting selection.
func ListOptions(d Defaults) Options {
	return Options{
		Keyboards: keygeom.Names(),
		Layouts:   pageLayouts(),
		Defaults:  d.withDefaults(),
	}
}

// KeyChars are the characters on a key: unshifted and shifted.
type KeyChars struct {
	Base  string `json:"base"`
	Shift string `json:"shift"`
}

// KeyboardResponse is a drawn keyboard and what each key types.
type KeyboardResponse struct {
	// SVG has a data-key attribute on each key shape, holding the key ID
	// (the same name as KeyboardEvent.code, such as KeyQ).
	SVG string `json:"svg"`
	// Keys maps a key ID to its characters, for the keys that type one.
	Keys map[string]KeyChars `json:"keys"`
	// Fingers maps a key ID to the finger that types it (0 to 7: left pinky to
	// right pinky). It depends on the keyboard only, not on the layout.
	Fingers map[string]int `json:"fingers"`
	// Grades maps a key ID to its strain grade (1 easiest to 5 hardest). Keys
	// that are not graded (the number row, backslash, and modifiers) are left out.
	Grades map[string]float64 `json:"grades"`
}

// Keyboard draws the named keyboard with the named layout.
func Keyboard(keyboard, layoutName string) (KeyboardResponse, error) {
	d := Defaults{Keyboard: keyboard, Layout: layoutName}.withDefaults()
	kb, err := keygeom.Get(d.Keyboard)
	if err != nil {
		return KeyboardResponse{}, err
	}
	lay, err := labels.Get(d.Layout)
	if err != nil {
		return KeyboardResponse{}, err
	}
	l, err := layout.Builtin(d.Layout)
	if err != nil {
		return KeyboardResponse{}, err
	}
	// The same label choices as keyimage's defaults.
	lay.UseTextSymbols()
	if kb.Name == "ansi" {
		lay.UseLongModifiers()
	} else {
		lay.Symbols["Backspace"] = "del"
	}
	th := render.DefaultTheme()
	th.TextSymbols = true
	th.KeyIDs = true

	keys := map[string]KeyChars{}
	for _, row := range keymodel.CharKeyIDs() {
		for _, id := range row {
			keys[id] = KeyChars{Base: string(l.Char(id)), Shift: string(l.ShiftChar(id))}
		}
	}
	keys[keymodel.SpaceID] = KeyChars{Base: " ", Shift: " "}
	keys[keymodel.EnterID] = KeyChars{Base: "\n", Shift: "\n"}

	cfg, err := settings.Default().WithKeyboard(d.Keyboard)
	if err != nil {
		return KeyboardResponse{}, err
	}
	fing, grade := map[string]int{}, map[string]float64{}
	for _, k := range keymodel.New(cfg).Keys {
		fing[k.ID] = int(k.Finger)
		if grades.Graded(k.ID) {
			grade[k.ID] = grades.Of(k.ID)
		}
	}
	return KeyboardResponse{SVG: render.SVG(kb, lay, nil, th), Keys: keys, Fingers: fing, Grades: grade}, nil
}

// MetricsRequest is the text to analyze and how to analyze it.
type MetricsRequest struct {
	Text     string `json:"text"`
	Layout   string `json:"layout"`
	Keyboard string `json:"keyboard"`
	Settings string `json:"settings"`
}

// Stat is one named number.
type Stat struct {
	Name  string  `json:"name"`
	Value float64 `json:"value"`
	// Unit is "%" for percentages, "m" for meters, and empty otherwise.
	Unit string `json:"unit"`
	// Digits is how many decimals to show.
	Digits int `json:"digits"`
	// Better is "lower" or "higher" when a change in that direction is an
	// improvement, and empty when neither direction is clearly better.
	Better string `json:"better,omitempty"`
}

// BigramStat is a frequent pair of keys.
type BigramStat struct {
	From  string  `json:"from"` // key ID
	To    string  `json:"to"`
	Label string  `json:"label"` // the two characters, for example "ed"
	Count int     `json:"count"`
	Pct   float64 `json:"pct"` // share of pairs
}

// MetricsResponse is the analysis of a text.
type MetricsResponse struct {
	// TotalKeys counts keystrokes and spaces. Ignored counts characters that
	// are not on any key of the layout.
	TotalKeys  int `json:"totalKeys"`
	Keystrokes int `json:"keystrokes"`
	Spaces     int `json:"spaces"`
	Ignored    int `json:"ignored"`
	Pairs      int `json:"pairs"`

	// Stats are the headline numbers, in display order.
	Stats []Stat `json:"stats"`
	// Fingers, Hands, and Rows are shares of keystrokes, in percent.
	Fingers []Stat `json:"fingers"`
	Hands   []Stat `json:"hands"`
	Rows    []Stat `json:"rows"`
	// Keys is the keystroke count for each key ID.
	Keys map[string]int `json:"keys"`
	// SameFingerBigrams are the most frequent same-finger pairs.
	SameFingerBigrams []BigramStat `json:"sameFingerBigrams"`
	// RollInBigrams, RollOutBigrams, ScissorBigrams, and LSBBigrams are the
	// most frequent pairs of each kind.
	RollInBigrams  []BigramStat `json:"rollInBigrams"`
	RollOutBigrams []BigramStat `json:"rollOutBigrams"`
	ScissorBigrams []BigramStat `json:"scissorBigrams"`
	LSBBigrams     []BigramStat `json:"lsbBigrams"`
	// Bigrams are the most frequent pairs of any kind.
	Bigrams []BigramStat `json:"bigrams"`
}

const topBigrams = 10

// setup is everything Metrics derives from the choices alone. It is read-only
// once built, so one is shared by every request with the same choices. The
// page asks again after each edit, almost always with the same choices.
type setup struct {
	board  *keymodel.Board
	layout *layout.Layout
	set    map[rune]bool
	unwrap bool
}

var (
	setupMu    sync.Mutex
	setupCache = map[Defaults]*setup{}
)

func setupFor(d Defaults) (*setup, error) {
	setupMu.Lock()
	defer setupMu.Unlock()
	if s, ok := setupCache[d]; ok {
		return s, nil
	}
	cfg, err := settings.Builtin(d.Settings)
	if err != nil {
		return nil, err
	}
	if cfg, err = cfg.WithKeyboard(d.Keyboard); err != nil {
		return nil, err
	}
	l, err := layout.Builtin(d.Layout)
	if err != nil {
		return nil, err
	}
	s := &setup{board: keymodel.New(cfg), layout: l, set: sim.CommonSet(l), unwrap: cfg.Unwrap}
	setupCache[d] = s
	return s, nil
}

// Metrics types req.Text on the layout and returns the metrics.
func Metrics(req MetricsRequest) (MetricsResponse, error) {
	d := Defaults{Keyboard: req.Keyboard, Layout: req.Layout, Settings: req.Settings}.withDefaults()
	s, err := setupFor(d)
	if err != nil {
		return MetricsResponse{}, err
	}
	board, l := s.board, s.layout
	text := req.Text
	if s.unwrap {
		text = corpus.Unwrap(text)
	}
	m := metrics.Stream(text, s.set, l, board)

	pct := func(name string, v float64) Stat { return Stat{Name: name, Value: v, Unit: "%", Digits: 2} }
	r := MetricsResponse{
		TotalKeys: m.TotalKeys(), Keystrokes: m.Keystrokes, Spaces: m.Spaces, Ignored: m.Ignored, Pairs: m.Pairs,
		Keys: m.Keys,
		Stats: []Stat{
			{Name: "Finger travel", Value: m.TravelM, Unit: "m", Digits: 2, Better: "lower"},
			{Name: "Same finger (SFU)", Value: m.SFUPct(), Unit: "%", Digits: 2, Better: "lower"},
			{Name: "Keystrokes per SFU", Value: m.KeystrokesPerSFU(), Digits: 2, Better: "higher"},
			{Name: "Same hand (SHU)", Value: m.SHUPct(), Unit: "%", Digits: 2},
			{Name: "Keystrokes per hand stroke", Value: m.MeanHandRun(), Digits: 2},
			{Name: "Middle columns", Value: m.MiddlePct(), Unit: "%", Digits: 2, Better: "lower"},
			{Name: "Rolls in", Value: m.RollInPct(), Unit: "%", Digits: 2, Better: "higher"},
			{Name: "Rolls out", Value: m.RollOutPct(), Unit: "%", Digits: 2, Better: "higher"},
			{Name: "Scissors", Value: m.ScissorPct(), Unit: "%", Digits: 2, Better: "lower"},
			{Name: "Lateral stretches", Value: m.LSBPct(), Unit: "%", Digits: 2, Better: "lower"},
			{Name: "Avg key strain (1-5)", Value: m.AvgStrain(), Digits: 2, Better: "lower"},
		},
		Hands: []Stat{pct("Left hand", m.HandPct(fingers.Left)), pct("Right hand", m.HandPct(fingers.Right))},
		Rows: []Stat{
			pct("Number row", m.RowPct(keymodel.RowNumber)),
			pct("Top row", m.RowPct(keymodel.RowTop)),
			pct("Home row", m.RowPct(keymodel.RowHome)),
			pct("Bottom row", m.RowPct(keymodel.RowBottom)),
		},
		SameFingerBigrams: bigramStats(m, board, l, func(b metrics.Bigram) bool { return b.SameFinger }),
		RollInBigrams:     bigramStats(m, board, l, func(b metrics.Bigram) bool { return b.RollIn }),
		RollOutBigrams:    bigramStats(m, board, l, func(b metrics.Bigram) bool { return b.RollOut }),
		ScissorBigrams:    bigramStats(m, board, l, func(b metrics.Bigram) bool { return b.Scissor }),
		LSBBigrams:        bigramStats(m, board, l, func(b metrics.Bigram) bool { return b.LSB }),
		Bigrams:           bigramStats(m, board, l, nil),
	}
	if r.Keys == nil {
		r.Keys = map[string]int{}
	}
	for f := fingers.Finger(0); f < fingers.Count; f++ {
		r.Fingers = append(r.Fingers, pct(f.String(), m.FingerPct(f)))
	}
	return r, nil
}

func bigramStats(m metrics.Metrics, b *keymodel.Board, l *layout.Layout, only func(metrics.Bigram) bool) []BigramStat {
	out := []BigramStat{}
	for _, bg := range m.TopBigrams(b, topBigrams, only) {
		p := 0.0
		if m.Pairs > 0 {
			p = 100 * float64(bg.Count) / float64(m.Pairs)
		}
		out = append(out, BigramStat{From: bg.From, To: bg.To, Label: keyLabel(l, bg.From) + keyLabel(l, bg.To), Count: bg.Count, Pct: p})
	}
	return out
}

// keyLabel is a key's unshifted character in upper case, or a symbol for Enter.
func keyLabel(l *layout.Layout, id string) string {
	switch id {
	case keymodel.EnterID:
		return "↵"
	case keymodel.SpaceID:
		return "␣"
	}
	return strings.ToUpper(string(l.Char(id)))
}
