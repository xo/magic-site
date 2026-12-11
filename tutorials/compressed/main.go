// Command compressed identifies what is inside gzip data with the option
// WithDecompress, and the decoder of compress/zlib.
package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"log"
	"time"

	"github.com/xo/magic"
	// The decoder of gzip and zlib. WithDecompress decodes only the
	// formats whose decoder the program imports.
	_ "github.com/xo/magic/compress/zlib"
)

func main() {
	ctx := context.Background()

	// A CSV file, compressed with gzip. The header holds a fixed name and
	// time, so that the output is the same on every run.
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	zw.Name = "prices.csv"
	zw.ModTime = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	if _, err := zw.Write([]byte("name,price\napple,1.25\npear,0.75\n")); err != nil {
		log.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		log.Fatal(err)
	}
	data := buf.Bytes()

	r, err := magic.Detect(ctx, data)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Without an option:")
	fmt.Println(" ", r.Description)
	fmt.Println(" ", r.ContentType())

	r, err = magic.Detect(ctx, data, magic.WithDecompress())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("WithDecompress:")
	fmt.Println(" ", r.Description)
	fmt.Println(" ", r.ContentType())

	r, err = magic.Detect(ctx, data, magic.WithUncompressNoReport())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("WithUncompressNoReport:")
	fmt.Println(" ", r.Description)
	fmt.Println(" ", r.ContentType())
}
