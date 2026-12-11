// Command all-matches keeps every match of the rules with WithAll, as
// file --keep-going does, and reads them from Result.Matches.
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/xo/magic"
)

func main() {
	ctx := context.Background()
	for _, name := range []string{"samples/doc.doc", "samples/msi.msi"} {
		// Without an option, the result is the first match.
		r, err := magic.DetectFile(ctx, name)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(name)
		fmt.Println("  first match:", r.Description)

		// With WithAll, Matches holds each match, in the order of file.
		r, err = magic.DetectFile(ctx, name, magic.WithAll())
		if err != nil {
			log.Fatal(err)
		}
		for i, m := range r.Matches {
			fmt.Printf("  match %d:     %s\n", i+1, m.Description)
		}
	}
}
