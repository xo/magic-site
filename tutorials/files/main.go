// Command files identifies the files of a folder with magic.DetectFile, as
// the file command does.
package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"

	"github.com/xo/magic"
)

func main() {
	ctx := context.Background()

	entries, err := os.ReadDir("samples")
	if err != nil {
		log.Fatal(err)
	}
	for _, e := range entries {
		name := "samples/" + e.Name()
		r, err := magic.DetectFile(ctx, name)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%s: %s\n", name, r.Description)
		fmt.Printf("%s: %s\n", name, r.ContentType())
	}

	// A folder is named by its kind.
	r, err := magic.DetectFile(ctx, "samples")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("samples: %s, %s\n", r.Description, r.MIME)

	// A file that does not exist is an error of the os package.
	_, err = magic.DetectFile(ctx, "samples/missing.png")
	fmt.Println("missing.png does not exist:", errors.Is(err, fs.ErrNotExist))
}
