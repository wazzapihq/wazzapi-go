package wazzapi

import (
	"context"
	"crypto/rand"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

type PullSubscriptionCreateRequest struct {
	SubscribedEvents []string `json:"subscribed_events"`
	Description      *string  `json:"description,omitempty"`
}

type PullSubscriptionUpdateRequest struct {
	SubscribedEvents []string `json:"subscribed_events,omitempty"`
	Description      *string  `json:"description,omitempty"`
	IsActive         *bool    `json:"is_active,omitempty"`
}

type PullSubscriptionResponse struct {
	ID               string   `json:"id"`
	SubscribedEvents []string `json:"subscribed_events"`
	IsActive         bool     `json:"is_active"`
	Status           string   `json:"status"`
	TokenPrefix      string   `json:"token_prefix"`
	Token            *string  `json:"token,omitempty"`
	NextOffset       int64    `json:"next_offset"`
	HeadOffset       int64    `json:"head_offset"`
	EarliestOffset   int64    `json:"earliest_offset"`
	PendingCount     int64    `json:"pending_count"`
	LastPollAt       *Time    `json:"last_poll_at,omitempty"`
	Description      *string  `json:"description,omitempty"`
	CreatedAt        Time     `json:"created_at"`
	UpdatedAt        Time     `json:"updated_at"`
}

type PullSubscriptionListResponse struct {
	Subscriptions []PullSubscriptionResponse `json:"subscriptions"`
	Total         int                        `json:"total"`
}

type PullTokenResponse struct {
	ID          string `json:"id"`
	Token       string `json:"token"`
	TokenPrefix string `json:"token_prefix"`
}

type PullEventEnvelope struct {
	SchemaVersion      int    `json:"schema_version"`
	ID                 string `json:"id"`
	EventID            string `json:"event_id"`
	EventType          string `json:"event_type"`
	Timestamp          Time   `json:"timestamp"`
	OrganizationID     string `json:"organization_id"`
	PullSubscriptionID string `json:"pull_subscription_id"`
	Sequence           int64  `json:"sequence"`
	Data               Object `json:"data"`
}

type PullEventBatch struct {
	Events     []PullEventEnvelope `json:"events"`
	NextOffset int64               `json:"next_offset"`
	HasMore    bool                `json:"has_more"`
}

type ListPullSubscriptionsOptions struct {
	Limit  int `url:"limit"`
	Offset int `url:"offset"`
}

type PollOptions struct {
	// Offset is the first sequence to read. Nil resumes from the server cursor.
	Offset *int64
	// Limit is the maximum batch size. The default is 100.
	Limit int
	// Wait is the long-poll wait. Zero returns at once.
	Wait time.Duration
	// PollerID identifies this consumer. A random ID is used when empty.
	PollerID string
}

// PullSubscriptionsService manages Pull subscriptions and polls their events.
type PullSubscriptionsService struct{ client *Client }

func (s *PullSubscriptionsService) List(ctx context.Context, opts *ListPullSubscriptionsOptions) (*PullSubscriptionListResponse, error) {
	return send[PullSubscriptionListResponse](ctx, s.client, http.MethodGet, "/api/v1/pull/subscriptions", query(opts), nil)
}

// Create returns the subscription with its one-time Token. Store the token:
// the API does not show it again.
func (s *PullSubscriptionsService) Create(ctx context.Context, req PullSubscriptionCreateRequest) (*PullSubscriptionResponse, error) {
	return send[PullSubscriptionResponse](ctx, s.client, http.MethodPost, "/api/v1/pull/subscriptions", nil, req)
}

func (s *PullSubscriptionsService) Get(ctx context.Context, subscriptionID string) (*PullSubscriptionResponse, error) {
	return send[PullSubscriptionResponse](ctx, s.client, http.MethodGet, "/api/v1/pull/subscriptions/{subscription_id}", nil, nil, "subscription_id", subscriptionID)
}

func (s *PullSubscriptionsService) Update(ctx context.Context, subscriptionID string, req PullSubscriptionUpdateRequest) (*PullSubscriptionResponse, error) {
	return send[PullSubscriptionResponse](ctx, s.client, http.MethodPatch, "/api/v1/pull/subscriptions/{subscription_id}", nil, req, "subscription_id", subscriptionID)
}

// RotateToken issues a new Pull token and revokes the previous one.
func (s *PullSubscriptionsService) RotateToken(ctx context.Context, subscriptionID string) (*PullTokenResponse, error) {
	return send[PullTokenResponse](ctx, s.client, http.MethodPost, "/api/v1/pull/subscriptions/{subscription_id}/token", nil, nil, "subscription_id", subscriptionID)
}

func (s *PullSubscriptionsService) Delete(ctx context.Context, subscriptionID string) error {
	_, err := send[Object](ctx, s.client, http.MethodDelete, "/api/v1/pull/subscriptions/{subscription_id}", nil, nil, "subscription_id", subscriptionID)
	return err
}

// Poll reads a batch of events. It authenticates with the Pull token of the
// subscription, not with the client credential.
func (s *PullSubscriptionsService) Poll(ctx context.Context, subscriptionID, token string, opts PollOptions) (*PullEventBatch, error) {
	p, err := path("/api/v1/pull/subscriptions/{subscription_id}/events", "subscription_id", subscriptionID)
	if err != nil {
		return nil, err
	}
	limit := opts.Limit
	if limit == 0 {
		limit = 100
	}
	pollerID := opts.PollerID
	if pollerID == "" {
		pollerID = randomUUID()
	}
	q := url.Values{"limit": {strconv.Itoa(limit)}, "timeout": {strconv.Itoa(int(opts.Wait.Seconds()))}}
	if opts.Offset != nil {
		q.Set("offset", strconv.FormatInt(*opts.Offset, 10))
	}
	resp, err := s.client.Do(ctx, &Request{
		Method:  http.MethodGet,
		Path:    p,
		Query:   q,
		Header:  http.Header{"Authorization": {"Bearer " + trimBearer(token)}, "X-Wazzapi-Poller-Id": {pollerID}},
		Timeout: opts.Wait + 10*time.Second,
	})
	if err != nil {
		return nil, err
	}
	out := &PullEventBatch{}
	return out, decode(resp.Body, out)
}

// Skip moves the cursor past a sequence that the consumer cannot process.
func (s *PullSubscriptionsService) Skip(ctx context.Context, subscriptionID string, sequence int64, reason string) (*PullSubscriptionResponse, error) {
	return send[PullSubscriptionResponse](ctx, s.client, http.MethodPost, "/api/v1/pull/subscriptions/{subscription_id}/events/{sequence}/skip", nil, Object{"reason": reason}, "subscription_id", subscriptionID, "sequence", strconv.FormatInt(sequence, 10))
}

func randomUUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}
