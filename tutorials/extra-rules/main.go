// Command extra-rules compares the answer of libmagic with the answer of
// WithExtraRules, which adds the rules of magic that libmagic does not have.
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/xo/magic"
)

func main() {
	ctx := context.Background()
	for _, name := range []string{"samples/fb2.fb2", "samples/emf.emf"} {
		r, err := magic.DetectFile(ctx, name)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(name)
		fmt.Printf("  libmagic:       %s, %s, %v\n", r.MIME, r.Description, r.Extensions)

		r, err = magic.DetectFile(ctx, name, magic.WithExtraRules())
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("  WithExtraRules: %s, %s, %v\n", r.MIME, r.Description, r.Extensions)
	}
}
