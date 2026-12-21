// Consume events over Pull long polling. Set WAZZAPI_API_KEY,
// WAZZAPI_PULL_SUBSCRIPTION_ID, and WAZZAPI_PULL_TOKEN. The offset lives in
// memory here; store it durably in production.
package main

import (
	"context"
	"log"
	"os"
	"os/signal"

	"github.com/wazzapihq/wazzapi-go-sdk"
)

type memoryOffsets struct{ offset *int64 }

func (m *memoryOffsets) Load(context.Context) (*int64, error) { return m.offset, nil }

func (m *memoryOffsets) Save(_ context.Context, offset int64) error {
	m.offset = &offset
	return nil
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	client, err := wazzapi.NewClient(wazzapi.WithAPIKey(os.Getenv("WAZZAPI_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	consumer := &wazzapi.PullConsumer{
		Client:         client,
		SubscriptionID: os.Getenv("WAZZAPI_PULL_SUBSCRIPTION_ID"),
		Token:          os.Getenv("WAZZAPI_PULL_TOKEN"),
		Offsets:        &memoryOffsets{},
		OnEvent: func(_ context.Context, event wazzapi.PullEventEnvelope) error {
			log.Printf("#%d %s", event.Sequence, event.EventType)
			return nil
		},
	}
	if err := consumer.Run(ctx); err != nil && ctx.Err() == nil {
		log.Fatal(err)
	}
}
