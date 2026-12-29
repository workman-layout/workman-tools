// Package keytesterweb is the web front end of keytester: a single page that
// draws a keyboard, lights up keys as you type, and shows typing metrics
// computed from the text.
//
// The page works out which physical key was pressed in the browser. The Go
// side draws the keyboard (Keyboard), computes metrics (Metrics), and serves
// both over a small JSON API (Handler, Serve). Keyboard and Metrics are plain
// functions of plain values, so they can also be called from a WASM build.
package keytesterweb
