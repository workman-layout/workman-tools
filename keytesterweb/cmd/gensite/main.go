// Command gensite writes site.json: everything the page needs to show the
// keyboard and the metrics panel before the WebAssembly module has loaded. That
// is the options, the drawn keyboard for each layout, and the metrics of no text.
//
//	go run ./keytesterweb/cmd/gensite > dist/site.json
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/workman-layout/workman-tools/keytesterweb"
)

// Site is the content of site.json.
type Site struct {
	Options keytesterweb.Options `json:"options"`
	// Keyboards maps a layout name to its drawn keyboard (on the default keyboard).
	Keyboards map[string]keytesterweb.KeyboardResponse `json:"keyboards"`
	// Empty is the metrics of an empty text: the page shows it (all zeros) until the first real result.
	Empty keytesterweb.MetricsResponse `json:"empty"`
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "gensite:", err)
		os.Exit(1)
	}
}

func run() error {
	opts := keytesterweb.ListOptions(keytesterweb.DefaultChoices)
	var err error
	site := Site{Options: opts, Keyboards: map[string]keytesterweb.KeyboardResponse{}}
	for _, name := range opts.Layouts {
		kb, err := keytesterweb.Keyboard(opts.Defaults.Keyboard, name)
		if err != nil {
			return err
		}
		site.Keyboards[name] = kb
	}
	if site.Empty, err = keytesterweb.Metrics(keytesterweb.MetricsRequest{}); err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(site)
}
