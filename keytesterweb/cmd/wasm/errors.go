//go:build js && wasm

package main

import "errors"

var errArgs = errors.New("missing arguments")
