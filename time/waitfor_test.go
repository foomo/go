package time_test

import (
	"context"
	"errors"
	"testing"
	"time"

	gotime "github.com/foomo/go/time"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWaitFor(t *testing.T) {
	t.Parallel()

	t.Run("success on first poll", func(t *testing.T) {
		t.Parallel()

		require.NoError(t, gotime.WaitFor(t.Context(), func(context.Context) (bool, error) {
			return true, nil
		}, time.Second, 10*time.Millisecond))
	})

	t.Run("error passthrough when done", func(t *testing.T) {
		t.Parallel()

		errBoom := errors.New("boom")
		err := gotime.WaitFor(t.Context(), func(context.Context) (bool, error) {
			return true, errBoom
		}, time.Second, 10*time.Millisecond)
		require.ErrorIs(t, err, errBoom)
	})

	t.Run("becomes true after retries", func(t *testing.T) {
		t.Parallel()

		calls := 0

		require.NoError(t, gotime.WaitFor(t.Context(), func(context.Context) (bool, error) {
			calls++
			return calls >= 3, nil
		}, time.Second, 5*time.Millisecond))
		assert.GreaterOrEqual(t, calls, 3)
	})

	t.Run("timeout", func(t *testing.T) {
		t.Parallel()

		err := gotime.WaitFor(t.Context(), func(context.Context) (bool, error) {
			return false, nil
		}, 100*time.Millisecond, 10*time.Millisecond)
		require.ErrorIs(t, err, context.DeadlineExceeded)
	})

	t.Run("timeout with last error", func(t *testing.T) {
		t.Parallel()

		errBoom := errors.New("boom")
		err := gotime.WaitFor(t.Context(), func(context.Context) (bool, error) {
			return false, errBoom
		}, 50*time.Millisecond, 10*time.Millisecond)
		require.ErrorIs(t, err, context.DeadlineExceeded)
		require.ErrorIs(t, err, errBoom)
	})

	t.Run("timeout drops earlier error", func(t *testing.T) {
		t.Parallel()

		calls := 0
		err := gotime.WaitFor(t.Context(), func(context.Context) (bool, error) {
			calls++
			if calls == 1 {
				return false, errors.New("boom")
			}

			return false, nil
		}, 100*time.Millisecond, 5*time.Millisecond)
		require.Equal(t, context.DeadlineExceeded, err)
	})

	t.Run("canceled context", func(t *testing.T) {
		t.Parallel()

		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		err := gotime.WaitFor(ctx, func(context.Context) (bool, error) {
			return false, nil
		}, time.Second, 10*time.Millisecond)
		require.ErrorIs(t, err, context.Canceled)
	})
}
