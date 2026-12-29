package time

import (
	"context"
	"fmt"
	"time"
)

// WaitFor repeatedly invokes the provided function until it returns true, the context is done, or the timeout elapses.
// An error returned together with true is returned as is; an error returned together with false is retried.
// On timeout it returns [context.DeadlineExceeded], also wrapping the error of the last attempt if there was one.
func WaitFor(ctx context.Context, fn func(context.Context) (bool, error), timeout, interval time.Duration) error {
	var lastErr error

	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {
		ok, err := fn(ctx)
		if ok {
			return err
		}

		lastErr = err

		if err := Sleep(ctx, interval); err != nil {
			return err
		}
	}

	if lastErr != nil {
		return fmt.Errorf("%w: %w", context.DeadlineExceeded, lastErr)
	}

	return context.DeadlineExceeded
}
