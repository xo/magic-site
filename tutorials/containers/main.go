// Command containers names the format inside a zip file or a Compound File
// with the package container, where libmagic names only the container.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/xo/magic"
	"github.com/xo/magic/container"
)

func main() {
	ctx := context.Background()
	entries, err := os.ReadDir("samples")
	if err != nil {
		log.Fatal(err)
	}
	for _, e := range entries {
		name := "samples/" + e.Name()
		f, err := os.Open(name)
		if err != nil {
			log.Fatal(err)
		}
		fi, err := f.Stat()
		if err != nil {
			log.Fatal(err)
		}

		r, err := magic.DetectReaderAt(ctx, f, fi.Size())
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%s\n  magic:     %s, %s\n", name, r.MIME, r.Description)

		// Ask container only for the results that name a container.
		format, err := container.Detect(f, fi.Size(), container.Limits{})
		if err != nil {
			log.Fatal(err)
		}
		if format != container.Unknown {
			fmt.Printf("  container: %s, %s\n", format.MIME(), format.Description())
		}
		if err := f.Close(); err != nil {
			log.Fatal(err)
		}
	}
}
