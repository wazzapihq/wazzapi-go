package wazzapi

import (
	"context"
	"net/http"
)

type ListWebhookSubscriptionsOptions struct {
	Limit      int   `url:"limit"`
	Offset     int   `url:"offset"`
	ActiveOnly *bool `url:"active_only"`
}

type ListWebhookSubscriptionEventsOptions struct {
	Limit  int `url:"limit"`
	Offset int `url:"offset"`
}

// WebhookSubscriptionsService manages webhook subscriptions. Responses are open objects, as in the Node SDK.
type WebhookSubscriptionsService struct{ client *Client }

func (s *WebhookSubscriptionsService) List(ctx context.Context, opts *ListWebhookSubscriptionsOptions) (Object, error) {
	return sendObject(ctx, s.client, http.MethodGet, "/api/v1/webhooks/subscriptions", query(opts), nil)
}

func (s *WebhookSubscriptionsService) Create(ctx context.Context, payload Object) (Object, error) {
	return sendObject(ctx, s.client, http.MethodPost, "/api/v1/webhooks/subscriptions", nil, payload)
}

func (s *WebhookSubscriptionsService) Get(ctx context.Context, webhookID string) (Object, error) {
	return sendObject(ctx, s.client, http.MethodGet, "/api/v1/webhooks/subscriptions/{webhook_id}", nil, nil, "webhook_id", webhookID)
}

func (s *WebhookSubscriptionsService) Update(ctx context.Context, webhookID string, payload Object) (Object, error) {
	return sendObject(ctx, s.client, http.MethodPatch, "/api/v1/webhooks/subscriptions/{webhook_id}", nil, payload, "webhook_id", webhookID)
}

func (s *WebhookSubscriptionsService) Delete(ctx context.Context, webhookID string) error {
	_, err := send[Object](ctx, s.client, http.MethodDelete, "/api/v1/webhooks/subscriptions/{webhook_id}", nil, nil, "webhook_id", webhookID)
	return err
}

func (s *WebhookSubscriptionsService) ListEvents(ctx context.Context, webhookID string, opts *ListWebhookSubscriptionEventsOptions) (Object, error) {
	return sendObject(ctx, s.client, http.MethodGet, "/api/v1/webhooks/subscriptions/{webhook_id}/events", query(opts), nil, "webhook_id", webhookID)
}

func (s *WebhookSubscriptionsService) Ping(ctx context.Context, webhookID string) (Object, error) {
	return sendObject(ctx, s.client, http.MethodPost, "/api/v1/webhooks/subscriptions/{webhook_id}/ping", nil, nil, "webhook_id", webhookID)
}
