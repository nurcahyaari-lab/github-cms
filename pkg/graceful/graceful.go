// Package graceful stops the parts of the app (the HTTP server, and anything added
// later) cleanly on SIGINT or SIGTERM. They stop at the same time, each with a time limit.
package graceful

import (
	"context"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

// Operation stops one part of the app. It gets a context that ends after
// Request.ShutdownPeriod, and should return by then.
type Operation func(ctx context.Context) error

// Request configures Shutdown.
type Request struct {
	// WarnPeriod is how long to wait after the signal before stopping anything.
	// It gives a load balancer (like a Kubernetes Service) time to stop sending
	// new requests to this instance. Zero means no wait.
	WarnPeriod time.Duration
	// ShutdownPeriod is the time limit for each Operation. Without a limit, one
	// stuck operation would block the shutdown forever. Zero means no limit.
	ShutdownPeriod time.Duration
	// Operations run at the same time, after WarnPeriod. Shutdown waits for all of them.
	Operations map[string]Operation
	// ForceShutdownChan, if set, starts the shutdown when it is closed, without
	// waiting for a signal. Tests use it.
	ForceShutdownChan chan struct{}
}

// ShutdownResult has the errors of the operations that did not stop cleanly,
// by operation name.
type ShutdownResult struct {
	Errors map[string]error
}

// Shutdown waits for SIGINT or SIGTERM, then runs every Operation at the same time
// (each limited by ShutdownPeriod) and returns when all of them are done.
//
// It does not call os.Exit. The caller decides how to exit, so its own deferred
// cleanup still runs.
func Shutdown(req Request) ShutdownResult {
	if len(req.Operations) == 0 {
		return ShutdownResult{}
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigCh)

	select {
	case sig := <-sigCh:
		log.Printf("graceful: received %s, shutting down", sig)
	case <-req.ForceShutdownChan:
		log.Printf("graceful: shutdown requested, shutting down")
	}

	if req.WarnPeriod > 0 {
		log.Printf("graceful: waiting %s for in-flight traffic to drain", req.WarnPeriod)
		time.Sleep(req.WarnPeriod)
	}

	var (
		mu   sync.Mutex
		errs = map[string]error{}
		wg   sync.WaitGroup
	)
	for name, op := range req.Operations {
		wg.Add(1)
		go func() {
			defer wg.Done()

			ctx := context.Background()
			if req.ShutdownPeriod > 0 {
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, req.ShutdownPeriod)
				defer cancel()
			}

			log.Printf("graceful: stopping %s", name)
			if err := op(ctx); err != nil {
				log.Printf("graceful: %s did not stop cleanly: %v", name, err)
				mu.Lock()
				errs[name] = err
				mu.Unlock()
				return
			}
			log.Printf("graceful: %s stopped", name)
		}()
	}
	wg.Wait()

	log.Printf("graceful: shutdown complete")
	return ShutdownResult{Errors: errs}
}
