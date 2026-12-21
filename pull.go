package wazzapi

import (
	"context"
	"errors"
	"time"
)

// OffsetStore persists the next Pull offset. Save runs only after OnEvent
// succeeds for the whole batch, so delivery is at least once.
type OffsetStore interface {
	Load(ctx context.Context) (*int64, error)
	Save(ctx context.Context, offset int64) error
}

// ErrCursorExpired means the stored offset is older than the retained
// events. Reset the offset store or skip ahead; the consumer cannot resume.
var ErrCursorExpired = errors.New("wazzapi: pull cursor expired")

// ErrPollerConflict means another poller holds the subscription.
var ErrPollerConflict = errors.New("wazzapi: another poller holds the pull subscription")

// PullConsumer long-polls one Pull subscription and hands events to OnEvent.
type PullConsumer struct {
	Client         *Client
	SubscriptionID string
	Token          string
	Offsets        OffsetStore
	OnEvent        func(ctx context.Context, event PullEventEnvelope) error
	// Wait is the long-poll wait. The default is 50 seconds.
	Wait time.Duration
	// Limit is the batch size. The default is 100.
	Limit int
	// PollerID identifies this consumer. A random ID is used when empty.
	PollerID string
}

// ConsumeOnce polls one batch, delivers it, and saves the next offset.
func (c *PullConsumer) ConsumeOnce(ctx context.Context) (int64, error) {
	if c.PollerID == "" {
		c.PollerID = randomUUID()
	}
	wait := c.Wait
	if wait == 0 {
		wait = 50 * time.Second
	}
	offset, err := c.Offsets.Load(ctx)
	if err != nil {
		return 0, err
	}
	batch, err := c.Client.PullSubscriptions.Poll(ctx, c.SubscriptionID, c.Token, PollOptions{Offset: offset, Limit: c.Limit, Wait: wait, PollerID: c.PollerID})
	if err != nil {
		var apiErr *APIError
		if errors.As(err, &apiErr) {
			switch apiErr.Code() {
			case "cursor_expired":
				return 0, errors.Join(ErrCursorExpired, err)
			case "poller_conflict":
				return 0, errors.Join(ErrPollerConflict, err)
			}
		}
		return 0, err
	}
	for _, event := range batch.Events {
		if err := c.OnEvent(ctx, event); err != nil {
			return 0, err
		}
	}
	if err := c.Offsets.Save(ctx, batch.NextOffset); err != nil {
		return 0, err
	}
	return batch.NextOffset, nil
}

// Run consumes until ctx ends. It waits and retries on a poller conflict or
// a 429, and returns any other error, including ErrCursorExpired.
func (c *PullConsumer) Run(ctx context.Context) error {
	for ctx.Err() == nil {
		_, err := c.ConsumeOnce(ctx)
		var backoff time.Duration
		switch {
		case err == nil:
			continue
		case errors.Is(err, ErrPollerConflict):
			backoff = 2 * time.Second
		case StatusCode(err) == 429:
			backoff = time.Second
		default:
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return err
		}
		select {
		case <-ctx.Done():
		case <-time.After(backoff):
		}
	}
	return ctx.Err()
}
