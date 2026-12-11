// Command filesystem identifies the files of a file system in memory with
// magic.DetectFS. The program gives the file system, so magic never calls
// the os package for the files.
package main

import (
	"context"
	"fmt"
	"io/fs"
	"log"
	"testing/fstest"

	"github.com/xo/magic"
)

// mapFS gives magic the files of an fstest.MapFS. It has no links, and
// every file can be written and run.
type mapFS struct{ fstest.MapFS }

func (m mapFS) Stat(name string) (magic.FileInfo, error) {
	fi, err := fs.Stat(m.MapFS, name)
	if err != nil {
		return magic.FileInfo{}, err
	}
	return magic.FileInfo{Mode: fi.Mode(), Size: fi.Size()}, nil
}

func (m mapFS) Lstat(name string) (magic.FileInfo, error) { return m.Stat(name) }

func (m mapFS) ReadLink(name string) (string, error) {
	return "", &fs.PathError{Op: "readlink", Path: name, Err: fs.ErrInvalid}
}

func (m mapFS) Access(name string, mode uint32) error {
	_, err := fs.Stat(m.MapFS, name)
	return err
}

func main() {
	ctx := context.Background()
	fsys := mapFS{fstest.MapFS{
		"site/index.html":   {Data: []byte("<!DOCTYPE html>\n<html><body>hi</body></html>\n")},
		"site/data.json":    {Data: []byte(`{"name": "magic", "stars": 5}` + "\n")},
		"site/empty.txt":    {Data: nil},
		"site/logo.svg":     {Data: []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"/>` + "\n")},
		"site/static/.keep": {Data: []byte{}},
	}}

	for _, name := range []string{
		"site/index.html",
		"site/data.json",
		"site/empty.txt",
		"site/logo.svg",
		"site/static",
		"site/missing.png",
	} {
		r, err := magic.DetectFS(ctx, fsys, name)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%s: %s\n", name, r.Description)
		fmt.Printf("%s: %s\n", name, r.ContentType())
	}
}
