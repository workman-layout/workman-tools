// Package keytesterweb is the web front end of keytester: a single page that
// draws a keyboard, lights up keys as you type, and shows typing metrics
// computed from the text.
//
// The page works out which physical key was pressed in the browser. The Go
// side draws the keyboard (Keyboard) and computes metrics (Metrics). It is
// compiled to WebAssembly (see cmd/wasm) and runs in the page, so
// the site is static and needs no server.
package keytesterweb
