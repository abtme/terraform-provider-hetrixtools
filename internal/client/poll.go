package client

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// ErrPollTimeout is wrapped by errors returned when the API never reflected a write.
var ErrPollTimeout = errors.New("timed out waiting for the API to reflect the change")

// PollTimeout bounds how long a write waits for the v3 read side to catch up.
// Observed lag is 5-15s; the margin covers a slow API day.
var (
	PollTimeout  = 90 * time.Second
	PollInterval = 3 * time.Second
)

// pollUntil retries f until it reports done. If the deadline passes it returns
// the last value seen alongside a timeout error so callers can still decide.
func pollUntil[T any](ctx context.Context, f func() (*T, bool, error)) (*T, error) {
	return pollFor(ctx, PollTimeout, f)
}

func pollFor[T any](ctx context.Context, timeout time.Duration, f func() (*T, bool, error)) (*T, error) {
	deadline := time.Now().Add(timeout)
	var last *T
	for {
		v, done, err := f()
		if err != nil {
			return last, err
		}
		if v != nil {
			last = v
		}
		if done {
			return v, nil
		}
		if time.Now().Add(PollInterval).After(deadline) {
			return last, fmt.Errorf("hetrixtools: %w (after %s)", ErrPollTimeout, timeout)
		}
		if err := sleep(ctx, PollInterval); err != nil {
			return last, err
		}
	}
}
