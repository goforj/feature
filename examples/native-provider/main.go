// Command nativeprovider exposes the native engine to an ordinary OpenFeature SDK client.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/goforj/feature"
	"github.com/goforj/feature/driver/openfeaturefeature"
	"github.com/open-feature/go-sdk/openfeature"
	"github.com/open-feature/go-sdk/openfeature/isolated"
)

// run leaves refresh and engine ownership with the application.
func run() error {
	ctx := context.Background()
	source, err := feature.NewMemorySource(feature.Document{Schema: 2, Flags: map[string]feature.Flag{"theme": {Default: "blue"}}})
	if err != nil {
		return err
	}
	engine, err := feature.Open(ctx, source)
	if err != nil {
		return err
	}
	// snippet:start native-provider
	provider := openfeaturefeature.NewProvider(engine)
	api := isolated.NewAPI()
	defer api.Shutdown(ctx)
	if err := api.SetProviderAndWait(ctx, provider); err != nil {
		return err
	}
	sdk := api.NewClient()
	theme, err := sdk.StringValue(ctx, "theme", "classic", openfeature.NewTargetlessEvaluationContext(nil))
	if err != nil {
		return err
	}
	fmt.Println("OpenFeature theme:", theme)
	// OpenFeature theme: blue
	// snippet:end native-provider
	return nil
}

// Output:
// OpenFeature theme: blue

// main reports errors after the example releases its resources.
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
