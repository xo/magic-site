//go:build !(js && wasm)

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
)

// main prints the report of each file that it gets, as JSON, one line each.
func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: demo FILE...")
		os.Exit(2)
	}
	enc := json.NewEncoder(os.Stdout)
	for _, name := range os.Args[1:] {
		data, err := os.ReadFile(name)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if err := enc.Encode(identify(context.Background(), name, data)); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}
