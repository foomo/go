package testing_test

import (
	"context"
	"net"
	"sync/atomic"
	"testing"

	gotesting "github.com/foomo/go/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fatalTB struct {
	testing.TB
	fatals atomic.Int32
}

// Context returns a canceled context, so that waiting fails at once.
func (t *fatalTB) Context() context.Context {
	ctx, cancel := context.WithCancel(t.TB.Context())
	cancel()

	return ctx
}

func (t *fatalTB) Fatal(_ ...any) {
	t.fatals.Add(1)
}

func TestWaitForFreePorts(t *testing.T) {
	t.Parallel()

	l, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)

	defer l.Close()

	addr, ok := l.Addr().(*net.TCPAddr)
	require.True(t, ok)

	gotesting.WaitForFreePorts(t, addr.Port)
}

func TestWaitForFreePorts_FailsOnce(t *testing.T) {
	t.Parallel()

	tb := &fatalTB{TB: t}
	gotesting.WaitForFreePorts(tb, gotesting.FreePorts(t, 2)...)
	assert.Equal(t, int32(1), tb.fatals.Load())
}
