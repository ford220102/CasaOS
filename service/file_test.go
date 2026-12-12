package service

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestInterruptReaderWriter(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var dst bytes.Buffer
	r := NewReader(ctx, strings.NewReader("sample"))
	w := NewWriter(ctx, &dst)
	n, err := io.Copy(w, r)
	if err != nil || n != 6 || dst.String() != "sample" {
		t.Fatalf("copy: bytes=%d, error=%v, data=%q", n, err, dst.String())
	}
	cancel()
	if n, err := r.Read(make([]byte, 1)); n != 0 || !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled read: bytes=%d, error=%v", n, err)
	}
	if n, err := w.Write([]byte("unexpected")); n != 0 || !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled write: bytes=%d, error=%v", n, err)
	}
	if dst.String() != "sample" {
		t.Fatal("canceled writer modified destination")
	}
}
