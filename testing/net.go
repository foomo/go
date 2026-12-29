package testing

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/foomo/go/net"
	"github.com/stretchr/testify/require"
)

// FreePort returns a free port on localhost, failing tb if none is available.
func FreePort(tb testing.TB) int {
	tb.Helper()

	port, err := net.FreePort(tb.Context())
	require.NoError(tb, err)

	return port
}

// FreePorts returns n free ports on localhost, failing tb if not all are available.
func FreePorts(tb testing.TB, n int) []int {
	tb.Helper()

	ports, err := net.FreePorts(tb.Context(), n)
	require.NoError(tb, err)

	return ports
}

// WaitForFreePorts blocks until each of ports accepts TCP connections on
// localhost, failing tb if any does not within 10 seconds.
func WaitForFreePorts(tb testing.TB, ports ...int) {
	tb.Helper()

	wg := sync.WaitGroup{}
	errs := make([]error, len(ports))

	for i, port := range ports {
		wg.Add(1)

		go func(port int) {
			defer wg.Done()

			errs[i] = net.WaitForFreePort(tb.Context(), port, 10*time.Second)
		}(port)
	}

	wg.Wait()

	if err := errors.Join(errs...); err != nil {
		tb.Fatal(err)
	}
}
