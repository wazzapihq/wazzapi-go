package wazzapi

import (
	"context"
	"net/http"
	"net/url"
)

type InteractiveButton struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type ButtonReplyRequest struct {
	PhoneNumber       string              `json:"phone_number"`
	Body              string              `json:"body"`
	Buttons           []InteractiveButton `json:"buttons"`
	WhatsAppAccountID string              `json:"whatsapp_account_id"`
	Footer            *string             `json:"footer,omitempty"`
	ContactID         *string             `json:"contact_id,omitempty"`
}

type CancelMessageResponse struct {
	Success   bool   `json:"success"`
	MessageID string `json:"message_id"`
	Status    string `json:"status"`
}

type InteractiveMessageResponse struct {
	Success   bool    `json:"success"`
	MessageID string  `json:"message_id"`
	Status    string  `json:"status"`
	RunID     *string `json:"run_id,omitempty"`
}

type InteractiveRow struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description *string `json:"description,omitempty"`
}

type InteractiveSection struct {
	Title string           `json:"title"`
	Rows  []InteractiveRow `json:"rows"`
}

type ListReplyRequest struct {
	PhoneNumber       string               `json:"phone_number"`
	Body              string               `json:"body"`
	ButtonText        string               `json:"button_text"`
	Sections          []InteractiveSection `json:"sections"`
	WhatsAppAccountID string               `json:"whatsapp_account_id"`
	Footer            *string              `json:"footer,omitempty"`
	ContactID         *string              `json:"contact_id,omitempty"`
}

type MessageItem struct {
	ID                string  `json:"id"`
	PhoneNumber       string  `json:"phone_number"`
	Content           string  `json:"content"`
	MessageType       string  `json:"message_type"`
	MediaType         *string `json:"media_type,omitempty"`
	MediaURL          *string `json:"media_url,omitempty"`
	Status            string  `json:"status"`
	Direction         string  `json:"direction"`
	RetryCount        int     `json:"retry_count"`
	ContactID         *string `json:"contact_id,omitempty"`
	ContactName       *string `json:"contact_name,omitempty"`
	WhatsAppAccountID string  `json:"whatsapp_account_id"`
	CampaignID        *string `json:"campaign_id,omitempty"`
	BatchID           *string `json:"batch_id,omitempty"`
	ScheduledFor      *Time   `json:"scheduled_for,omitempty"`
	CreatedAt         Time    `json:"created_at"`
	SentAt            *Time   `json:"sent_at,omitempty"`
	DeliveredAt       *Time   `json:"delivered_at,omitempty"`
	ReadAt            *Time   `json:"read_at,omitempty"`
}

type MessageListResponse struct {
	Messages    []MessageItem `json:"messages"`
	TotalCount  int           `json:"total_count"`
	HasMore     bool          `json:"has_more"`
	CurrentPage int           `json:"current_page"`
	TotalPages  int           `json:"total_pages"`
}

type MessageResponse struct {
	ID                string  `json:"id"`
	PhoneNumber       string  `json:"phone_number"`
	Content           string  `json:"content"`
	MessageType       string  `json:"message_type"`
	MediaType         *string `json:"media_type,omitempty"`
	MediaURL          *string `json:"media_url,omitempty"`
	Status            string  `json:"status"`
	Direction         string  `json:"direction"`
	FailureReason     *string `json:"failure_reason,omitempty"`
	RetryCount        int     `json:"retry_count"`
	WhatsAppMessageID *string `json:"whatsapp_message_id,omitempty"`
	VariableValues    Object  `json:"variable_values,omitempty"`
	ContactID         *string `json:"contact_id,omitempty"`
	ContactName       *string `json:"contact_name,omitempty"`
	WhatsAppAccountID string  `json:"whatsapp_account_id"`
	CampaignID        *string `json:"campaign_id,omitempty"`
	BatchID           *string `json:"batch_id,omitempty"`
	ScheduledFor      *Time   `json:"scheduled_for,omitempty"`
	QueuedAt          *Time   `json:"queued_at,omitempty"`
	SentAt            *Time   `json:"sent_at,omitempty"`
	DeliveredAt       *Time   `json:"delivered_at,omitempty"`
	ReadAt            *Time   `json:"read_at,omitempty"`
	FailedAt          *Time   `json:"failed_at,omitempty"`
	CreatedAt         Time    `json:"created_at"`
	UpdatedAt         Time    `json:"updated_at"`
}

type MessageStatsResponse struct {
	Total       int            `json:"total"`
	ByStatus    map[string]int `json:"by_status"`
	ByDirection map[string]int `json:"by_direction"`
	Last7Days   int            `json:"last_7_days"`
	Last30Days  int            `json:"last_30_days"`
}

type RetryMessageResponse struct {
	Success   bool    `json:"success"`
	MessageID string  `json:"message_id"`
	RunID     *string `json:"run_id,omitempty"`
	Status    string  `json:"status"`
}

type SendMessageRequest struct {
	PhoneNumber       string   `json:"phone_number"`
	WhatsAppAccountID string   `json:"whatsapp_account_id"`
	Content           *string  `json:"content,omitempty"`
	TemplateID        *string  `json:"template_id,omitempty"`
	CustomVariables   Object   `json:"custom_variables,omitempty"`
	MessageType       *string  `json:"message_type,omitempty"`
	MediaType         *string  `json:"media_type,omitempty"`
	MediaURL          *string  `json:"media_url,omitempty"`
	MediaBase64       *string  `json:"media_base64,omitempty"`
	Filename          *string  `json:"filename,omitempty"`
	Mimetype          *string  `json:"mimetype,omitempty"`
	Caption           *string  `json:"caption,omitempty"`
	Latitude          *float64 `json:"latitude,omitempty"`
	Longitude         *float64 `json:"longitude,omitempty"`
	LocationTitle     *string  `json:"location_title,omitempty"`
	LocationAddress   *string  `json:"location_address,omitempty"`
	Contacts          []Object `json:"contacts,omitempty"`
	ContactID         *string  `json:"contact_id,omitempty"`
	ScheduledFor      *Time    `json:"scheduled_for,omitempty"`
	ValidatePhone     *bool    `json:"validate_phone,omitempty"`
	StatusCallbackURL *string  `json:"status_callback_url,omitempty"`
}

type SendMessageResponse struct {
	Success   bool    `json:"success"`
	MessageID string  `json:"message_id"`
	Status    string  `json:"status"`
	RunID     *string `json:"run_id,omitempty"`
}

type ListMessagesOptions struct {
	Limit             int    `url:"limit"`
	Offset            int    `url:"offset"`
	Status            string `url:"status"`
	Direction         string `url:"direction"`
	WhatsAppAccountID string `url:"whatsapp_account_id"`
	Search            string `url:"search"`
	SortBy            string `url:"sort_by"`
	SortOrder         string `url:"sort_order"`
}

// MessagesService sends WhatsApp messages and reads message history.
type MessagesService struct{ client *Client }

// Lookup finds a message by its WhatsApp provider message ID.
func (s *MessagesService) Lookup(ctx context.Context, whatsappMessageID string) (*MessageResponse, error) {
	return send[MessageResponse](ctx, s.client, http.MethodGet, "/api/v1/messages/lookup", url.Values{"whatsapp_message_id": {whatsappMessageID}}, nil)
}

func (s *MessagesService) List(ctx context.Context, opts *ListMessagesOptions) (*MessageListResponse, error) {
	return send[MessageListResponse](ctx, s.client, http.MethodGet, "/api/v1/messages", query(opts), nil)
}

func (s *MessagesService) Get(ctx context.Context, messageID string) (*MessageResponse, error) {
	return send[MessageResponse](ctx, s.client, http.MethodGet, "/api/v1/messages/{message_id}", nil, nil, "message_id", messageID)
}

func (s *MessagesService) Stats(ctx context.Context) (*MessageStatsResponse, error) {
	return send[MessageStatsResponse](ctx, s.client, http.MethodGet, "/api/v1/messages/stats/summary", nil, nil)
}

func (s *MessagesService) Send(ctx context.Context, req SendMessageRequest) (*SendMessageResponse, error) {
	return send[SendMessageResponse](ctx, s.client, http.MethodPost, "/api/v1/messages/send", nil, req)
}

func (s *MessagesService) SendImage(ctx context.Context, req SendMessageRequest) (*SendMessageResponse, error) {
	return send[SendMessageResponse](ctx, s.client, http.MethodPost, "/api/v1/messages/send/image", nil, req)
}

func (s *MessagesService) SendVideo(ctx context.Context, req SendMessageRequest) (*SendMessageResponse, error) {
	return send[SendMessageResponse](ctx, s.client, http.MethodPost, "/api/v1/messages/send/video", nil, req)
}

func (s *MessagesService) SendVoice(ctx context.Context, req SendMessageRequest) (*SendMessageResponse, error) {
	return send[SendMessageResponse](ctx, s.client, http.MethodPost, "/api/v1/messages/send/voice", nil, req)
}

func (s *MessagesService) SendDocument(ctx context.Context, req SendMessageRequest) (*SendMessageResponse, error) {
	return send[SendMessageResponse](ctx, s.client, http.MethodPost, "/api/v1/messages/send/document", nil, req)
}

func (s *MessagesService) SendLocation(ctx context.Context, req SendMessageRequest) (*SendMessageResponse, error) {
	return send[SendMessageResponse](ctx, s.client, http.MethodPost, "/api/v1/messages/send/location", nil, req)
}

func (s *MessagesService) SendContact(ctx context.Context, req SendMessageRequest) (*SendMessageResponse, error) {
	return send[SendMessageResponse](ctx, s.client, http.MethodPost, "/api/v1/messages/send/contact", nil, req)
}

// SendButtons sends an interactive message with reply buttons.
func (s *MessagesService) SendButtons(ctx context.Context, req ButtonReplyRequest) (*InteractiveMessageResponse, error) {
	return send[InteractiveMessageResponse](ctx, s.client, http.MethodPost, "/api/v1/messages/send/interactive/buttons", nil, req)
}

// SendList sends an interactive message with a list of selectable rows.
func (s *MessagesService) SendList(ctx context.Context, req ListReplyRequest) (*InteractiveMessageResponse, error) {
	return send[InteractiveMessageResponse](ctx, s.client, http.MethodPost, "/api/v1/messages/send/interactive/list", nil, req)
}

func (s *MessagesService) Retry(ctx context.Context, messageID string) (*RetryMessageResponse, error) {
	return send[RetryMessageResponse](ctx, s.client, http.MethodPost, "/api/v1/messages/{message_id}/retry", nil, nil, "message_id", messageID)
}

// Cancel cancels a scheduled message that has not been sent yet.
func (s *MessagesService) Cancel(ctx context.Context, messageID string) (*CancelMessageResponse, error) {
	return send[CancelMessageResponse](ctx, s.client, http.MethodPost, "/api/v1/messages/{message_id}/cancel", nil, nil, "message_id", messageID)
}
