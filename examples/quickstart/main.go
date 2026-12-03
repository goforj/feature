// Command quickstart demonstrates typed targeting and live updates with request consistency.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/goforj/feature"
)

// run changes a live setting while a captured request retains its original decision.
func run() error {
	// snippet:start construction
	// Keep this flag local to the process for the demo.
	ctx := context.Background()
	document := feature.Document{
		Schema: feature.TypedSchemaVersion,
		Flags: map[string]feature.Flag{
			"checkout-v2": {
				Default: false,
				Rules: []feature.Rule{
					{Attributes: map[string]string{"plan": "pro"}, Value: true},
				},
			},
		},
	}
	source, err := feature.NewMemorySource(document)
	if err != nil {
		return err
	}
	engine, err := feature.Open(ctx, source)
	if err != nil {
		return err
	}
	// snippet:end construction

	// snippet:start quickstart-values
	// Evaluate checkout for one tenant and plan.
	target := feature.Target{
		Key:        "tenant:acme",
		Attributes: map[string]any{"plan": "pro"},
	}
	features := feature.New(engine)
	flags := features.For(target)
	fmt.Println("New checkout:", flags.Enabled(ctx, "checkout-v2"))
	// New checkout: true

	// snippet:end quickstart-values

	// snippet:start quickstart-typed
	// Add typed settings to the same document and load the updated revision.
	document.Flags["theme"] = feature.Flag{Default: "midnight"}
	document.Flags["page-size"] = feature.Flag{Default: 50}
	document.Flags["sample-rate"] = feature.Flag{Default: 0.25}
	document.Flags["layout"] = feature.Flag{Default: map[string]any{"columns": 3}}
	if err := source.Replace(document); err != nil {
		return err
	}
	if err := engine.Refresh(ctx); err != nil {
		return err
	}

	fmt.Println("Theme:", flags.String(ctx, "theme", "classic").Value)
	// Theme: midnight

	fmt.Println("Page size:", flags.Int(ctx, "page-size", 25).Value)
	// Page size: 50

	fmt.Println("Sample rate:", flags.Float(ctx, "sample-rate", 0).Value)
	// Sample rate: 0.25

	type layoutConfig struct {
		Columns int `json:"columns"`
	}
	layout := feature.ObjectAs(ctx, flags, "layout", layoutConfig{Columns: 1})
	fmt.Println("Columns:", layout.Value.Columns)
	// Columns: 3
	// snippet:end quickstart-typed

	// snippet:start quickstart-refresh
	snapshot, err := features.Snapshot()
	if err != nil {
		return err
	}
	request := snapshot.For(target)
	document.Flags["theme"] = feature.Flag{Default: "sunrise"}
	if err := source.Replace(document); err != nil {
		return err
	}
	if err := engine.Refresh(ctx); err != nil {
		return err
	}
	fmt.Println("Live theme:", flags.String(ctx, "theme", "classic").Value)
	// Live theme: sunrise

	fmt.Println("Captured request theme:", request.String(ctx, "theme", "classic").Value)
	// Captured request theme: midnight
	// snippet:end quickstart-refresh

	// snippet:start enabled
	subject := feature.Subject{Key: "tenant:acme", Attributes: map[string]string{"plan": "pro"}}
	fmt.Println("Native checkout:", engine.Enabled(ctx, "checkout-v2", false, subject))
	// Native checkout: true
	// snippet:end enabled

	// snippet:start evaluate
	decision := engine.Evaluate(ctx, "unknown-feature", false, subject)
	fmt.Println("Unknown feature:", decision.Value, decision.Reason)
	// Unknown feature: false missing
	// snippet:end evaluate
	return nil
}

// Output:
// New checkout: true
// Theme: midnight
// Page size: 50
// Sample rate: 0.25
// Columns: 3
// Live theme: sunrise
// Captured request theme: midnight
// Native checkout: true
// Unknown feature: false missing

// main reports errors after the example releases its resources.
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
