// Command errors shows the errors of magic: a *DetectError with
// WithErrors, and ErrStopped when the context of a call is done.
package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"testing/fstest"

	"github.com/xo/magic"
)

// mapFS gives magic the files of an fstest.MapFS, as in the tutorial of
// DetectFS.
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
	fsys := mapFS{fstest.MapFS{}}

	// By default, DetectFS describes a missing file, as file does.
	r, err := magic.DetectFS(context.Background(), fsys, "missing.png")
	fmt.Println("default:")
	fmt.Printf("  description %q, error %v\n", r.Description, err)

	// With WithErrors, it returns the error, as file -E does. The error is
	// a *DetectError, which names the forms that failed.
	r, err = magic.DetectFS(context.Background(), fsys, "missing.png", magic.WithErrors())
	fmt.Println("WithErrors:")
	fmt.Printf("  description %q, error %v\n", r.Description, err)
	var de *magic.DetectError
	if errors.As(err, &de) {
		fmt.Println("  the description failed:", de.Failed(magic.FormDescription))
		fmt.Println("  the MIME type failed:  ", de.Failed(magic.FormMIME))
	}

	// A call stops when its context is done. Its error wraps ErrStopped
	// and the error of the context.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = magic.Detect(ctx, "hello\n")
	fmt.Println("a context that is done:")
	fmt.Println(" ", err)
	fmt.Println("  errors.Is(err, magic.ErrStopped):", errors.Is(err, magic.ErrStopped))
	fmt.Println("  errors.Is(err, context.Canceled):", errors.Is(err, context.Canceled))
}
