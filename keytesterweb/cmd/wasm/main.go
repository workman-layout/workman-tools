//go:build js && wasm

// Command wasm is the key tester's metrics compiled to WebAssembly. It
// registers one function on the global object:
//
//	ktMetrics(requestJSON)  takes a MetricsRequest and returns a MetricsResponse
//
// Both are JSON strings. The keyboards are drawn ahead of time (see gensite).
// On failure the JSON is {"error": "..."}.
package main

import (
	"encoding/json"
	"syscall/js"

	"github.com/workman-layout/workman-tools/keytesterweb"
)

func reply(v any, err error) any {
	if err != nil {
		v = map[string]string{"error": err.Error()}
	}
	b, merr := json.Marshal(v)
	if merr != nil {
		b = []byte(`{"error":"encoding the response failed"}`)
	}
	return string(b)
}

func main() {
	js.Global().Set("ktMetrics", js.FuncOf(func(this js.Value, args []js.Value) any {
		var req keytesterweb.MetricsRequest
		if len(args) < 1 {
			return reply(nil, errArgs)
		}
		if err := json.Unmarshal([]byte(args[0].String()), &req); err != nil {
			return reply(nil, err)
		}
		return reply(keytesterweb.Metrics(req))
	}))
	select {} // keep the functions alive
}
