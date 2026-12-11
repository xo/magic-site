// Command compare prints the MIME type that four Go packages give for the
// same files: magic, net/http, gabriel-vasile/mimetype and h2non/filetype.
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/gabriel-vasile/mimetype"
	"github.com/h2non/filetype"
	"github.com/xo/magic"
)

func main() {
	ctx := context.Background()
	entries, err := os.ReadDir("samples")
	if err != nil {
		log.Fatal(err)
	}
	for _, e := range entries {
		data, err := os.ReadFile("samples/" + e.Name())
		if err != nil {
			log.Fatal(err)
		}

		r, err := magic.Detect(ctx, data)
		if err != nil {
			log.Fatal(err)
		}

		// net/http reads at most 512 bytes, and adds a charset to text.
		std, _, _ := strings.Cut(http.DetectContentType(data), ";")

		// mimetype adds a charset to text too.
		mt, _, _ := strings.Cut(mimetype.Detect(data).String(), ";")

		// filetype gives Unknown for a type that it does not know.
		ft := "-"
		if kind, err := filetype.Match(data); err == nil && kind != filetype.Unknown {
			ft = kind.MIME.Value
		}

		fmt.Println(e.Name())
		fmt.Println("  magic:   ", r.MIME)
		fmt.Println("  net/http:", std)
		fmt.Println("  mimetype:", mt)
		fmt.Println("  filetype:", ft)
		// Only magic describes the content, as the file command does.
		fmt.Println("  magic describes it as:", r.Description)
	}
}
