package feature

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"
)

// Source supplies a full document; Client serializes calls to the borrowed source.
// Implementations must honor cancellation, must not mutate returned data during
// Refresh, and must not call back into the owning client's Refresh.
type Source interface {
	Load(context.Context) (Document, error)
}

// Status reports process-local freshness and bounded aggregate evaluation counts.
type Status struct {
	Revision        string
	LastAttempt     time.Time
	LastSuccess     time.Time
	LastError       error
	LastNotifyError error
	Evaluations     uint64
	Fallbacks       uint64
}

// Client owns immutable snapshots and borrows a required Source without closing it.
// Construct clients with Open; a zero Client is not initialized.
// Application services normally read through New(client); retain Client for source lifecycle.
type Client struct {
	source      Source
	gate        chan struct{}
	state       atomic.Pointer[compiled]
	running     atomic.Bool
	mu          sync.Mutex
	status      Status
	evaluations atomic.Uint64
	fallbacks   atomic.Uint64
	clock       func() time.Time
	notifier    Notifier
	tracker     Tracker
	subscribers map[chan Change]bool
}

// Open loads and validates the initial document synchronously without starting workers.
func Open(ctx context.Context, source Source, options ...ClientOption) (*Client, error) {
	config := clientConfig{clock: time.Now}
	for _, option := range options {
		option(&config)
	}
	client := &Client{source: source, gate: make(chan struct{}, 1), clock: config.clock, notifier: config.notifier, tracker: config.tracker, subscribers: map[chan Change]bool{}}
	if err := client.Refresh(ctx); err != nil {
		return nil, err
	}
	return client, nil
}

// Snapshot captures the complete current revision without waiting for source I/O.
func (c *Client) Snapshot() *View {
	return &View{state: c.state.Load(), at: c.clock()}
}

// Enabled returns a local decision and counts fallback failures without recording keys.
func (c *Client) Enabled(ctx context.Context, key string, fallback bool, subject Subject) bool {
	return c.Evaluate(ctx, key, fallback, subject).Value
}

// Evaluate explains a decision against the latest published snapshot.
func (c *Client) Evaluate(ctx context.Context, key string, fallback bool, subject Subject) Decision {
	decision := c.Snapshot().Evaluate(ctx, key, fallback, subject)
	c.evaluations.Add(1)
	if decision.Err != nil {
		c.fallbacks.Add(1)
	}
	return decision
}

// loadCompiled reuses immutable revisions only for the native memory source.
// Wrappers must still run their own Load policy and return untrusted input.
func loadCompiled(ctx context.Context, source Source) (*compiled, error) {
	if memory, ok := source.(*MemorySource); ok {
		state := memory.state.Load()
		if state == nil {
			return nil, ErrInvalidDocument
		}
		return state, nil
	}
	doc, err := source.Load(ctx)
	if err != nil {
		if errors.Is(err, ErrInvalidDocument) {
			return nil, ErrInvalidDocument
		}
		return nil, ErrSource
	}
	return compile(doc)
}

// Refresh serializes loads and atomically publishes only complete valid documents.
// Source failures are redacted; context errors and document errors stay classified.
func (c *Client) Refresh(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case c.gate <- struct{}{}:
		defer func() { <-c.gate }()
	case <-ctx.Done():
		return ctx.Err()
	}
	// Acquisition and cancellation may both be ready, so recheck before invoking a source.
	if err := ctx.Err(); err != nil {
		return err
	}
	attempt := time.Now()
	previous := c.state.Load()
	next, err := loadCompiled(ctx, c.source)
	if canceled := ctx.Err(); canceled != nil {
		err = canceled
	}
	if err == nil {
		c.state.Store(next)
	}
	c.mu.Lock()
	previousError := c.status.LastError
	c.status.LastAttempt = attempt
	c.status.LastError = err
	if err == nil {
		c.status.LastSuccess = time.Now()
		c.status.Revision = c.state.Load().revision
	}
	c.mu.Unlock()
	next = c.state.Load()
	if previous == nil || previous.revision != next.revision || previousError != err {
		change := Change{Err: err}
		if previous != nil {
			change.PreviousRevision = previous.revision
		}
		if next != nil {
			change.Revision = next.revision
			change.Keys = changedKeys(previous, next)
		}
		c.publishChange(ctx, change)
	}
	return err
}

// Run refreshes on ticks until cancellation, retaining valid state after load errors.
// The caller owns the goroutine and must wait for Run to return during shutdown.
func (c *Client) Run(ctx context.Context, interval time.Duration) error {
	if interval < 10*time.Millisecond {
		return ErrInvalidInterval
	}
	if !c.running.CompareAndSwap(false, true) {
		return ErrAlreadyRunning
	}
	defer c.running.Store(false)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			_ = c.Refresh(ctx)
		}
	}
}

// Status returns a detached freshness record; view evaluations are intentionally uncounted.
func (c *Client) Status() Status {
	c.mu.Lock()
	status := c.status
	c.mu.Unlock()
	status.Evaluations = c.evaluations.Load()
	status.Fallbacks = c.fallbacks.Load()
	return status
}
