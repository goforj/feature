// Command validation demonstrates explicit authoring feedback and redacted runtime errors.
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/goforj/feature"
)

// run locates a missing variant without putting definition details into ordinary error text.
func run() error {
	// snippet:start validation
	document := feature.Document{
		Schema: feature.TypedSchemaVersion,
		Flags: map[string]feature.Flag{
			"theme": {DefaultVariant: "missing"},
		},
	}
	if err := feature.Validate(document); err != nil {
		var issue *feature.ValidationError
		if !errors.As(err, &issue) {
			return err
		}
		fmt.Println("Definition path:", issue.Path)
		// Definition path: /flags/theme/default_variant

		fmt.Println("Problem:", issue.Problem)
		// Problem: default variant must reference the flag's variant catalog

		fmt.Println("Runtime classification:", err)
		// Runtime classification: feature: invalid document
	}
	// snippet:end validation
	return nil
}

// Output:
// Definition path: /flags/theme/default_variant
// Problem: default variant must reference the flag's variant catalog
// Runtime classification: feature: invalid document

// main reports errors after the example releases its resources.
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
