package cli

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestPollAdaptiveFastDetection(t *testing.T) {
	calls := 0
	start := time.Now()
	v, err := pollAdaptive(context.Background(), 5*time.Second, func(ctx context.Context) (int, bool, error) {
		calls++
		return calls, calls >= 3, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if v != 3 {
		t.Fatalf("v = %d", v)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("detection took %v, want well under the 5s cap", elapsed)
	}
}

func TestPollAdaptiveCapsBackoff(t *testing.T) {
	var times []time.Time
	calls := 0
	_, err := pollAdaptive(context.Background(), 200*time.Millisecond, func(ctx context.Context) (int, bool, error) {
		calls++
		times = append(times, time.Now())
		return calls, calls >= 5, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for i := 2; i < len(times); i++ {
		gap := times[i].Sub(times[i-1])
		if gap > 300*time.Millisecond {
			t.Fatalf("gap %d was %v, exceeding the 200ms cap", i, gap)
		}
	}
}

func TestPollAdaptiveCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(50 * time.Millisecond)
		cancel()
	}()
	_, err := pollAdaptive(ctx, 5*time.Second, func(ctx context.Context) (int, bool, error) {
		return 0, false, nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v", err)
	}
}

func TestPollAdaptiveError(t *testing.T) {
	sentinel := errors.New("boom")
	_, err := pollAdaptive(context.Background(), time.Second, func(ctx context.Context) (int, bool, error) {
		return 0, false, sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("err = %v", err)
	}
}
