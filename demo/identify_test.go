package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"slices"
	"testing"
)

func TestIdentifyGIF(t *testing.T) {
	t.Parallel()
	rep := identify(context.Background(), "a.gif", []byte("GIF89a\x40\x01\xc8\x00\xf7\x00\x00"))
	if rep.Error != "" {
		t.Fatalf("expected no error, got: %v", rep.Error)
	}
	if want := "GIF image data, version 89a, 320 x 200"; rep.Description != want {
		t.Errorf("expected %q, got: %q", want, rep.Description)
	}
	if want := "image/gif; charset=binary"; rep.ContentType != want {
		t.Errorf("expected %q, got: %q", want, rep.ContentType)
	}
	if !slices.Equal(rep.Extensions, []string{"gif"}) {
		t.Errorf("expected %q, got: %q", []string{"gif"}, rep.Extensions)
	}
}

func TestIdentifyGzip(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write([]byte("hello\n")); err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	rep := identify(context.Background(), "a.gz", buf.Bytes())
	if want := "application/gzip"; rep.MIME != want {
		t.Errorf("expected %q, got: %q", want, rep.MIME)
	}
	if want := "ASCII text"; rep.Inside != want {
		t.Errorf("expected %q, got: %q", want, rep.Inside)
	}
	if len(rep.Embedded) != 1 || rep.Embedded[0].Format != "gzip" {
		t.Errorf("expected one gzip match of the walker, got: %+v", rep.Embedded)
	}
}
