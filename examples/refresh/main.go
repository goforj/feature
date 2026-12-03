// Command refresh demonstrates complete file replacement and captured request views.
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/goforj/feature"
)

// run adopts a new document while preserving an earlier request's view.
func run() error {
	ctx := context.Background()
	dir, err := os.MkdirTemp("", "feature-example-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "flags.json")
	if err := os.WriteFile(path, []byte(`{"schema":1,"flags":{"checkout-v2":{"default":false}}}`), 0600); err != nil {
		return err
	}
	// snippet:start file
	engine, err := feature.Open(ctx, feature.NewFileSource(path))
	if err != nil {
		return err
	}
	features := feature.New(engine)
	// snippet:end file

	// snippet:start snapshot
	view, err := features.Snapshot()
	if err != nil {
		return err
	}
	fmt.Println("Captured checkout:", view.Enabled(ctx, "checkout-v2"))
	// Captured checkout: false
	// snippet:end snapshot

	// snippet:start refresh
	next := path + ".next"
	if err := os.WriteFile(next, []byte(`{"schema":1,"flags":{"checkout-v2":{"default":true}}}`), 0600); err != nil {
		return err
	}
	if err := os.Rename(next, path); err != nil {
		return err
	}
	if err := engine.Refresh(ctx); err != nil {
		return err
	}
	fmt.Println("Current checkout:", features.Enabled(ctx, "checkout-v2"))
	// Current checkout: true

	fmt.Println("Captured checkout:", view.Enabled(ctx, "checkout-v2"))
	// Captured checkout: false
	// snippet:end refresh

	// snippet:start status
	status := engine.Status()
	fmt.Println("Refresh healthy:", status.LastError == nil && !status.LastSuccess.IsZero())
	// Refresh healthy: true
	// snippet:end status
	return nil
}

// Output:
// Captured checkout: false
// Current checkout: true
// Captured checkout: false
// Refresh healthy: true

// main reports errors after the example releases its resources.
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
