package graceful

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestShutdownRunsAllOperationsAtOnce(t *testing.T) {
	force := make(chan struct{})
	close(force)

	var stopped atomic.Int32
	slow := func(context.Context) error {
		time.Sleep(100 * time.Millisecond)
		stopped.Add(1)
		return nil
	}

	start := time.Now()
	res := Shutdown(Request{
		ForceShutdownChan: force,
		Operations:        map[string]Operation{"a": slow, "b": slow, "c": slow},
	})
	if len(res.Errors) != 0 || stopped.Load() != 3 {
		t.Fatalf("errors = %v, stopped = %d", res.Errors, stopped.Load())
	}
	if took := time.Since(start); took > 250*time.Millisecond {
		t.Fatalf("operations ran one after another: took %s", took)
	}
}

func TestShutdownPeriodLimitsStuckOperations(t *testing.T) {
	force := make(chan struct{})
	close(force)

	res := Shutdown(Request{
		ForceShutdownChan: force,
		ShutdownPeriod:    50 * time.Millisecond,
		Operations: map[string]Operation{
			"stuck": func(ctx context.Context) error { <-ctx.Done(); return ctx.Err() },
			"ok":    func(context.Context) error { return nil },
		},
	})
	if !errors.Is(res.Errors["stuck"], context.DeadlineExceeded) || res.Errors["ok"] != nil {
		t.Fatalf("errors = %v", res.Errors)
	}
}

func TestShutdownWithoutOperationsReturnsAtOnce(t *testing.T) {
	if res := Shutdown(Request{}); len(res.Errors) != 0 {
		t.Fatalf("errors = %v", res.Errors)
	}
}
