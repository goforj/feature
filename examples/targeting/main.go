// Command targeting demonstrates exact attributes and stable percentage targeting.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/goforj/feature"
)

// run enables a checkout experiment for a stable subset of pro tenants.
func run() error {
	ctx := context.Background()
	// snippet:start decode
	document, err := feature.Decode([]byte(`{
  "schema": 1,
  "flags": {
   "checkout-v2": {
    "default": false,
    "rules": [{
     "attributes": {"plan": "pro"},
     "rollout": {"basis_points": 1000, "salt": "checkout-2026"},
     "value": true
    }]
   }
  }
 }`))
	if err != nil {
		return err
	}
	// snippet:end decode
	source, err := feature.NewMemorySource(document)
	if err != nil {
		return err
	}
	engine, err := feature.Open(ctx, source)
	if err != nil {
		return err
	}
	features := feature.New(engine)
	subject := feature.Target{Key: "tenant:demo-2", Attributes: map[string]any{"plan": "pro"}}
	fmt.Println("Pro tenant:", features.For(subject).Enabled(ctx, "checkout-v2"))
	// Pro tenant: true
	subject.Attributes["plan"] = "free"
	fmt.Println("Free tenant:", features.For(subject).Enabled(ctx, "checkout-v2"))
	// Free tenant: false
	return nil
}

// Output:
// Pro tenant: true
// Free tenant: false

// main reports errors after the example releases its resources.
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
