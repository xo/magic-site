// Command walk finds the files that are embedded in a firmware image with
// the package walk, as binwalk does, and lists the members of each match.
package main

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"log"
	"time"

	"github.com/xo/magic/walk"
	// Every format of binwalk-ng. A program can import only the groups that
	// it needs, such as walk/format/compressed.
	_ "github.com/xo/magic/walk/format/all"
)

// image returns a small firmware image: a header of zeros, a gzip stream
// and a zip file, with padding between them.
func image() []byte {
	date := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	var out bytes.Buffer
	out.Write(make([]byte, 256))

	zw := gzip.NewWriter(&out)
	zw.Name = "kernel.bin"
	zw.ModTime = date
	if _, err := zw.Write(bytes.Repeat([]byte("kernel "), 64)); err != nil {
		log.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		log.Fatal(err)
	}
	out.Write(make([]byte, 512-out.Len()%512))

	w := zip.NewWriter(&out)
	w.SetOffset(int64(out.Len()))
	for _, f := range []struct{ name, body string }{
		{"etc/hostname", "router\n"},
		{"etc/version", "1.2.3\n"},
	} {
		fw, err := w.CreateHeader(&zip.FileHeader{Name: f.name, Method: zip.Deflate, Modified: date})
		if err != nil {
			log.Fatal(err)
		}
		if _, err := fw.Write([]byte(f.body)); err != nil {
			log.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		log.Fatal(err)
	}
	out.Write(make([]byte, 128))
	return out.Bytes()
}

func main() {
	ctx := context.Background()
	data := image()
	fmt.Printf("the image holds %d bytes\n", len(data))
	for e, err := range walk.WalkBytes(ctx, data) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%#06x  %-8s %s\n", e.Offset, e.Format, e.Description)
		for m, err := range e.Members(ctx) {
			if err != nil {
				log.Fatal(err)
			}
			if m.Mode.IsRegular() {
				fmt.Printf("          member %s, %d bytes\n", m.Name, m.Size)
			}
		}
	}
}
