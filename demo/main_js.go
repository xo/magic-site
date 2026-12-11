//go:build js && wasm

package main

import (
	"context"
	"encoding/json"
	"syscall/js"
)

// main gives the page the function magicIdentify(name, bytes), which
// returns the report of a file as JSON, and then waits for calls.
func main() {
	js.Global().Set("magicIdentify", js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) != 2 {
			return `{"error":"magicIdentify needs a name and a Uint8Array"}`
		}
		data := make([]byte, args[1].Get("length").Int())
		js.CopyBytesToGo(data, args[1])
		buf, err := json.Marshal(identify(context.Background(), args[0].String(), data))
		if err != nil {
			return `{"error":"the report cannot be written as JSON"}`
		}
		return string(buf)
	}))
	// The page waits for this event. Node, which the test uses, has no
	// dispatchEvent.
	if js.Global().Get("dispatchEvent").Type() == js.TypeFunction {
		js.Global().Call("dispatchEvent", js.Global().Get("Event").New("magic-ready"))
	}
	select {}
}
