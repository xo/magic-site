// Command extract writes the files that the walker finds in a firmware
// image under a folder, with walk.Extract and an os.Root.
package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/xo/magic/walk"
	_ "github.com/xo/magic/walk/format/all"
)

// image returns a small firmware image: a header of zeros and a tar file
// compressed with gzip.
func image() []byte {
	date := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	var tgz bytes.Buffer
	zw := gzip.NewWriter(&tgz)
	zw.ModTime = date
	tw := tar.NewWriter(zw)
	for _, f := range []struct{ name, body string }{
		{"etc/hostname", "router\n"},
		{"etc/init.d/rcS", "#!/bin/sh\necho start\n"},
	} {
		hdr := &tar.Header{Name: f.name, Mode: 0o644, Size: int64(len(f.body)), ModTime: date}
		if err := tw.WriteHeader(hdr); err != nil {
			log.Fatal(err)
		}
		if _, err := tw.Write([]byte(f.body)); err != nil {
			log.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		log.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		log.Fatal(err)
	}
	return append(make([]byte, 512), tgz.Bytes()...)
}

func main() {
	ctx := context.Background()

	// The folder that the files go to. An os.Root keeps every file and
	// every link of the extraction inside it.
	dir, err := os.MkdirTemp("", "extract")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)
	root, err := os.OpenRoot(dir)
	if err != nil {
		log.Fatal(err)
	}
	defer root.Close()

	// WithDepth(1) also walks the files of each match, so the walker finds
	// the tar file inside the gzip data.
	for e, err := range walk.WalkBytes(ctx, image(), walk.WithDepth(1)) {
		if err != nil {
			log.Fatal(err)
		}
		where := "the image"
		if e.Member != "" {
			where = e.Member
		}
		fmt.Printf("depth %d: %s at %#x of %s\n", e.Depth, e.Format, e.Offset, where)
		if !e.Extractable() {
			continue
		}
		sub := "match-" + strconv.Itoa(e.Depth) + "-" + strconv.FormatInt(e.Offset, 16)
		if err := root.Mkdir(sub, 0o755); err != nil {
			log.Fatal(err)
		}
		r, err := root.OpenRoot(sub)
		if err != nil {
			log.Fatal(err)
		}
		if err := walk.Extract(ctx, r, e); err != nil {
			log.Fatal(err)
		}
		if err := r.Close(); err != nil {
			log.Fatal(err)
		}
	}

	// List what the extraction wrote, with paths relative to the folder.
	err = fs.WalkDir(root.FS(), ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type().IsRegular() {
			fi, err := d.Info()
			if err != nil {
				return err
			}
			fmt.Printf("wrote %s, %d bytes\n", filepath.ToSlash(path), fi.Size())
		}
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}
}
