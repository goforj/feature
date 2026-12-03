// Command polling demonstrates an owned refresh goroutine with bounded shutdown.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/goforj/feature"
)

// run waits for a live update and joins its refresh goroutine before exiting.
func run() error {
	ctx := context.Background()
	source, err := feature.NewMemorySource(feature.Document{Schema: 1, Flags: map[string]feature.Flag{}})
	if err != nil {
		return err
	}
	engine, err := feature.Open(ctx, source)
	if err != nil {
		return err
	}
	features := feature.New(engine)
	// snippet:start run
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- engine.Run(runCtx, 20*time.Millisecond) }()
	// snippet:end run

	// snippet:start replace
	if err := source.Replace(feature.Document{
		Schema: feature.SchemaVersion,
		Flags:  map[string]feature.Flag{"checkout-v2": {Default: true}},
	}); err != nil {
		return err
	}
	// Existing clients adopt replacements on their next refresh.
	// snippet:end replace

	deadline := time.NewTimer(3 * time.Second)
	defer deadline.Stop()
	tick := time.NewTicker(5 * time.Millisecond)
	defer tick.Stop()
	for !features.Enabled(ctx, "checkout-v2") {
		select {
		case <-deadline.C:
			return errors.New("refresh did not converge")
		case <-tick.C:
		}
	}
	fmt.Println("Live checkout:", features.Enabled(ctx, "checkout-v2"))
	// Live checkout: true
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		return fmt.Errorf("refresh loop stopped without cancellation: %v", err)
	}
	fmt.Println("Refresh loop stopped")
	// Refresh loop stopped
	return nil
}

// Output:
// Live checkout: true
// Refresh loop stopped

// main reports errors after the example releases its resources.
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
