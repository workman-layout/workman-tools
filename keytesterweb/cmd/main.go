// Command keytesterweb serves the key tester web page: a keyboard that lights up
// as you type, with typing metrics computed live from the text.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"runtime"

	"github.com/workman-layout/workman-tools/keytesterweb"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run starts the web server and runs until interrupted.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("keytesterweb", flag.ContinueOnError)
	fs.SetOutput(stderr)
	addr := fs.String("addr", "127.0.0.1:8080", "address to listen on (use :8080 to allow other machines)")
	open := fs.Bool("open", false, "open the page in the default browser")
	d := keytesterweb.DefaultChoices
	fs.StringVar(&d.Layout, "layout", d.Layout, "starting layout")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	// Fail on bad starting choices now, not when the page first loads.
	if _, err := keytesterweb.Keyboard(d.Keyboard, d.Layout); err != nil {
		fmt.Fprintln(stderr, "keytesterweb:", err)
		return 2
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	err := keytesterweb.Serve(ctx, *addr, d, func(url string) {
		fmt.Fprintf(stdout, "keytesterweb: serving %s (Ctrl-C to stop)\n", url)
		if *open {
			if err := openBrowser(url); err != nil {
				fmt.Fprintln(stderr, "keytesterweb: could not open the browser:", err)
			}
		}
	})
	if err != nil {
		fmt.Fprintln(stderr, "keytesterweb:", err)
		return 1
	}
	return 0
}

func openBrowser(url string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("open", url).Start()
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	}
	return exec.Command("xdg-open", url).Start()
}
