// Command first-program identifies bytes and a string with magic.Detect.
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/xo/magic"
)

func main() {
	ctx := context.Background()

	// The first 13 bytes of a GIF image of 320 by 200 pixels.
	gif := []byte("GIF89a\x40\x01\xc8\x00\xf7\x00\x00")
	r, err := magic.Detect(ctx, gif)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Description:", r.Description)
	fmt.Println("MIME:       ", r.MIME)
	fmt.Println("Charset:    ", r.Charset)
	fmt.Println("ContentType:", r.ContentType())
	fmt.Println("Extensions: ", r.Extensions)

	// Detect also takes a string.
	r, err = magic.Detect(ctx, "#!/bin/sh\necho hello\n")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println()
	fmt.Println("Description:", r.Description)
	fmt.Println("ContentType:", r.ContentType())
}
