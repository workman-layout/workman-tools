// Command keytester compares keyboard layouts on typing metrics.
package main

import (
	"fmt"
	"os"
)

const usage = `usage: keytester <command> [args]

commands:
  analyze -layout A[,B...]|all -text FILE[,FILE...] [-settings default|compat] [-format table|heatfill]
                          analyze one or more layouts on one or more texts
                          (table: layouts side by side; heatfill: one keyimage overlay per layout,
                          as a multi-document YAML stream)
`

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		fmt.Fprint(os.Stderr, usage)
		return 2
	}
	switch args[0] {
	case "analyze":
		return runAnalyze(args[1:], os.Stdout, os.Stderr)
	case "-h", "-help", "--help", "help":
		fmt.Print(usage)
		return 0
	}
	fmt.Fprintf(os.Stderr, "keytester: unknown command %q\n\n%s", args[0], usage)
	return 2
}
