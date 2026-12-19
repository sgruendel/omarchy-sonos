package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"
	"testing/synctest"
)

type failResultWriter struct{}

func (failResultWriter) Write(p []byte) (int, error) {
	if bytes.Contains(p, []byte(`"result"`)) {
		return 0, io.ErrClosedPipe
	}
	return len(p), nil
}

func TestRunClosesInputOnEarlyReturn(t *testing.T) {
	for _, reason := range []string{"cancellation", "output error"} {
		t.Run(reason, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				a, _, _, _ := fixture(t)
				in, w := io.Pipe()
				defer w.Close()
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				done := make(chan error, 1)
				go func() { done <- a.Run(ctx, in, failResultWriter{}, false) }()
				synctest.Wait() // The scanner is blocked waiting for a command.
				var want error
				if reason == "cancellation" {
					cancel()
				} else {
					want = io.ErrClosedPipe
					if _, err := io.WriteString(w, "{}\n"); err != nil {
						t.Fatal(err)
					}
				}
				if err := <-done; !errors.Is(err, want) {
					t.Fatalf("Run returned %v, want %v", err, want)
				}
				if _, err := io.WriteString(w, "{}\n"); !errors.Is(err, io.ErrClosedPipe) {
					t.Fatalf("command pipe still open after Run: %v", err)
				}
			})
		})
	}
}
