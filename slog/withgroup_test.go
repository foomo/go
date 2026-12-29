package slog_test

import (
	"io"
	"log/slog"
	"strings"
	"sync"
	"testing"

	goslog "github.com/foomo/go/slog"
	"github.com/stretchr/testify/assert"
)

type outputTB struct {
	testing.TB
	w io.Writer
}

func (t outputTB) Output() io.Writer {
	return t.w
}

// TestWithGroupKeepsAttrs ensures attrs are kept when a group is opened later
// and are qualified only with the groups open when they were added.
func TestWithGroupKeepsAttrs(t *testing.T) {
	var out strings.Builder

	l := slog.New(goslog.NewTestHandler(outputTB{TB: t, w: &out}))
	l.With("a", 1).WithGroup("g").With("b", 2).WithGroup("h").Info("m", "c", 3)
	assert.Contains(t, out.String(), "[INFO] m a=1 g.b=2 g.h.c=3\n")
}

// TestWithGroupConcurrent ensures parallel log calls do not share the backing
// array of the open groups. It only fails with the race detector enabled.
func TestWithGroupConcurrent(t *testing.T) {
	l := slog.New(goslog.NewTestHandler(outputTB{TB: t, w: io.Discard})).
		WithGroup("a").WithGroup("b").WithGroup("c")

	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 100 {
				l.Info("m", slog.Group("x", "k", 1))
			}
		})
	}

	wg.Wait()
}

// TestWithGroupEmpty covers the empty-name short-circuit in WithGroup.
// slog.Logger.WithGroup("") short-circuits in stdlib and never reaches the
// handler, so call the handler directly.
func TestWithGroupEmpty(t *testing.T) {
	h := goslog.NewTestHandler(t)
	if got := h.WithGroup(""); got != h {
		t.Error("WithGroup(\"\") should return the same handler")
	}

	_ = slog.New(h)
}
