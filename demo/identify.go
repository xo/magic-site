// Command demo is the program of the demo of the site. Built for js/wasm,
// it gives the page a function that identifies the bytes of a file, in the
// browser (D7). Built for another system, it prints the same report for
// each file that it gets, so that the report can be tested and compared.
package main

import (
	"bytes"
	"context"
	"slices"
	"strings"

	"github.com/xo/magic"
	_ "github.com/xo/magic/compress/bzip2"
	_ "github.com/xo/magic/compress/xz"
	_ "github.com/xo/magic/compress/zlib"
	_ "github.com/xo/magic/compress/zstd"
	"github.com/xo/magic/container"
	"github.com/xo/magic/walk"
	_ "github.com/xo/magic/walk/format/all"
)

// maxEntries is the most matches of the walker that a report lists.
const maxEntries = 64

// Report is what the demo shows for one file. Its JSON names are the names
// that src/scripts/demo.ts reads.
type Report struct {
	Name        string   `json:"name"`
	Size        int      `json:"size"`
	Description string   `json:"description"`
	MIME        string   `json:"mime"`
	Charset     string   `json:"charset"`
	ContentType string   `json:"contentType"`
	Extensions  []string `json:"extensions"`
	Apple       string   `json:"apple"`
	KeepGoing   string   `json:"keepGoing"`
	Inside      string   `json:"inside"`
	InsideMIME  string   `json:"insideMime"`
	Container   string   `json:"container"`
	Embedded    []Entry  `json:"embedded"`
	More        bool     `json:"more"`
	Error       string   `json:"error"`
}

// Entry is one match of the walker.
type Entry struct {
	Offset      int64  `json:"offset"`
	Format      string `json:"format"`
	Description string `json:"description"`
}

// identify returns the report of data, a file named name.
func identify(ctx context.Context, name string, data []byte) Report {
	rep := Report{Name: name, Size: len(data)}
	r, err := magic.Detect(ctx, data)
	if err != nil {
		rep.Error = err.Error()
		return rep
	}
	rep.Description = r.Description
	rep.MIME = r.MIME
	rep.Charset = r.Charset
	rep.ContentType = r.ContentType()
	rep.Extensions = r.Extensions
	rep.Apple = r.Apple

	// Every match, as file --keep-going prints them.
	if all, err := magic.Detect(ctx, data, magic.WithAll()); err == nil && len(all.Matches) > 1 {
		rep.KeepGoing = all.Description
	}

	// What is inside compressed data, as file -z prints it. libmagic also
	// tries to decode a zip file with gzip, and reports that it cannot run
	// gzip. The demo leaves that answer out.
	if in, err := magic.Detect(ctx, data, magic.WithUncompressNoReport()); err == nil &&
		in.Description != r.Description && !strings.HasPrefix(in.MIME, "application/x-decompression-error") {
		rep.Inside = in.Description
		rep.InsideMIME = in.MIME
	}

	// The format inside a zip file, a Compound File or a Mobipocket book.
	if f, err := container.Detect(bytes.NewReader(data), int64(len(data)), container.Limits{}); err == nil && f != container.Unknown {
		rep.Container = f.MIME() + ", " + f.Description()
	}

	// The files that are embedded in the data, as binwalk finds them.
	for e, err := range walk.WalkBytes(ctx, data) {
		if err != nil {
			rep.Error = err.Error()
			break
		}
		if len(rep.Embedded) == maxEntries {
			rep.More = true
			break
		}
		rep.Embedded = append(rep.Embedded, Entry{e.Offset, e.Format, e.Description})
	}
	rep.Extensions = slices.Clip(rep.Extensions)
	return rep
}
