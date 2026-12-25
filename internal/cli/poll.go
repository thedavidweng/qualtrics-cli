package cli

import (
	"context"
	"time"
)

// pollAdaptive polls fetch immediately, then backs off exponentially from a
// fast initial delay up to maxInterval, so fast jobs are detected quickly
// while long-running jobs settle into the caller's requested cadence.
func pollAdaptive[T any](ctx context.Context, maxInterval time.Duration, fetch func(context.Context) (T, bool, error)) (T, error) {
	const initialDelay = 100 * time.Millisecond
	delay := initialDelay
	for {
		v, done, err := fetch(ctx)
		if err != nil || done {
			return v, err
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			var zero T
			return zero, ctx.Err()
		case <-timer.C:
		}
		delay *= 2
		if delay > maxInterval {
			delay = maxInterval
		}
	}
}
