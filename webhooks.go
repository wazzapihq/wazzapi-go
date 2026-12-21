package wazzapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

const (
	SignatureHeader = "X-Wazzapi-Signature"
	EventHeader     = "X-Wazzapi-Event"
	EventIDHeader   = "X-Wazzapi-Event-ID"
	signaturePrefix = "sha256="
)

var (
	// ErrWebhookVerification means a missing header or a bad signature.
	// Reject the request.
	ErrWebhookVerification = errors.New("wazzapi: webhook verification failed")
	// ErrWebhookParse means the verified body is not a supported event.
	ErrWebhookParse = errors.New("wazzapi: webhook payload is not valid")
)

type PublicWebhookMessageData struct {
	MessageID         string  `json:"message_id"`
	WhatsAppMessageID *string `json:"whatsapp_message_id,omitempty"`
	PhoneNumber       string  `json:"phone_number"`
	AccountName       *string `json:"account_name,omitempty"`
	Status            string  `json:"status"`
	Direction         string  `json:"direction"`
	MessageType       string  `json:"message_type"`
	Content           *string `json:"content,omitempty"`
	ConversationID    *string `json:"conversation_id,omitempty"`
	MediaType         *string `json:"media_type,omitempty"`
	MediaURL          *string `json:"media_url,omitempty"`
	MediaFilename     *string `json:"media_filename,omitempty"`
	MediaMimetype     *string `json:"media_mimetype,omitempty"`
	Payload           Object  `json:"payload,omitempty"`
	SenderName        *string `json:"sender_name,omitempty"`
	Source            *string `json:"source,omitempty"`
	ChatType          *string `json:"chat_type,omitempty"`
	GroupJID          *string `json:"group_jid,omitempty"`
	GroupName         *string `json:"group_name,omitempty"`
	ReplyToMessageID  *string `json:"reply_to_message_id,omitempty"`
	ReplyToWhatsappID *string `json:"reply_to_whatsapp_id,omitempty"`
	QuotePreview      *string `json:"quote_preview,omitempty"`
	QuoteMessageType  *string `json:"quote_message_type,omitempty"`
	QuoteSenderLabel  *string `json:"quote_sender_label,omitempty"`
	CreatedAt         *Time   `json:"created_at,omitempty"`
	Message           Object  `json:"message,omitempty"`
	FailureReason     *string `json:"failure_reason,omitempty"`
	Reason            *string `json:"reason,omitempty"`
	SentAt            *Time   `json:"sent_at,omitempty"`
	DeliveredAt       *Time   `json:"delivered_at,omitempty"`
	ReadAt            *Time   `json:"read_at,omitempty"`
	FailedAt          *Time   `json:"failed_at,omitempty"`
	WhatsAppAccountID string  `json:"whatsapp_account_id"`
	CampaignID        *string `json:"campaign_id,omitempty"`
	BatchID           *string `json:"batch_id,omitempty"`
}

type PublicWebhookDeviceData struct {
	MessageID         string  `json:"message_id"`
	WhatsAppMessageID *string `json:"whatsapp_message_id,omitempty"`
	PhoneNumber       string  `json:"phone_number"`
	AccountName       *string `json:"account_name,omitempty"`
	Status            string  `json:"status"`
	Direction         string  `json:"direction"`
	MessageType       string  `json:"message_type"`
	FailureReason     *string `json:"failure_reason,omitempty"`
	Reason            *string `json:"reason,omitempty"`
	SentAt            *Time   `json:"sent_at,omitempty"`
	DeliveredAt       *Time   `json:"delivered_at,omitempty"`
	ReadAt            *Time   `json:"read_at,omitempty"`
	FailedAt          *Time   `json:"failed_at,omitempty"`
	WhatsAppAccountID string  `json:"whatsapp_account_id"`
	CampaignID        *string `json:"campaign_id,omitempty"`
	BatchID           *string `json:"batch_id,omitempty"`
}

// WebhookEvent is a verified webhook delivery. Exactly one of Message and
// Device is set, chosen by the event_type prefix ("message." or "device.").
type WebhookEvent struct {
	ID                 string  `json:"id"`
	EventType          string  `json:"event_type"`
	Timestamp          Time    `json:"timestamp"`
	OrganizationID     string  `json:"organization_id"`
	WebhookID          string  `json:"webhook_id"`
	SchemaVersion      int     `json:"schema_version,omitempty"`
	EventID            string  `json:"event_id,omitempty"`
	Sequence           *int64  `json:"sequence,omitempty"`
	PullSubscriptionID *string `json:"pull_subscription_id,omitempty"`

	Message *PublicWebhookMessageData `json:"-"`
	Device  *PublicWebhookDeviceData  `json:"-"`
	// Raw is the data object as sent.
	Raw json.RawMessage `json:"data"`
}

// GenerateWebhookSignature returns "sha256=<hex HMAC-SHA256>" of the body.
func GenerateWebhookSignature(body []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return signaturePrefix + hex.EncodeToString(mac.Sum(nil))
}

// VerifyWebhookSignature compares the signature in constant time.
func VerifyWebhookSignature(body []byte, signature, secret string) bool {
	return hmac.Equal([]byte(GenerateWebhookSignature(body, secret)), []byte(strings.TrimSpace(signature)))
}

// WebhookHandler verifies and parses webhook deliveries with one secret.
type WebhookHandler struct{ Secret string }

// VerifyHeaders checks the signature over the raw body and the event headers.
// Pass the exact body bytes, before any JSON parsing.
func (h WebhookHandler) VerifyHeaders(body []byte, header http.Header) error {
	signature := header.Get(SignatureHeader)
	switch {
	case signature == "":
		return fmt.Errorf("%w: missing %s header", ErrWebhookVerification, SignatureHeader)
	case !VerifyWebhookSignature(body, signature, h.Secret):
		return fmt.Errorf("%w: invalid signature", ErrWebhookVerification)
	case header.Get(EventHeader) == "":
		return fmt.Errorf("%w: missing %s header", ErrWebhookVerification, EventHeader)
	case header.Get(EventIDHeader) == "":
		return fmt.Errorf("%w: missing %s header", ErrWebhookVerification, EventIDHeader)
	}
	return nil
}

// Parse decodes a body without verifying it. Use VerifyAndParse for
// requests from the network.
func (h WebhookHandler) Parse(body []byte) (*WebhookEvent, error) {
	event := &WebhookEvent{}
	if err := json.Unmarshal(body, event); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrWebhookParse, err)
	}
	var err error
	switch {
	case event.EventType == "":
		return nil, fmt.Errorf("%w: missing event_type", ErrWebhookParse)
	case strings.HasPrefix(event.EventType, "message."):
		event.Message = &PublicWebhookMessageData{}
		err = json.Unmarshal(event.Raw, event.Message)
	case strings.HasPrefix(event.EventType, "device."):
		event.Device = &PublicWebhookDeviceData{}
		err = json.Unmarshal(event.Raw, event.Device)
	default:
		return nil, fmt.Errorf("%w: unsupported event type %q", ErrWebhookParse, event.EventType)
	}
	if err != nil {
		return nil, fmt.Errorf("%w: data: %v", ErrWebhookParse, err)
	}
	return event, nil
}

// VerifyAndParse verifies the headers and signature, parses the body, and
// checks that the event header matches event_type.
func (h WebhookHandler) VerifyAndParse(body []byte, header http.Header) (*WebhookEvent, error) {
	if err := h.VerifyHeaders(body, header); err != nil {
		return nil, err
	}
	event, err := h.Parse(body)
	if err != nil {
		return nil, err
	}
	if header.Get(EventHeader) != event.EventType {
		return nil, fmt.Errorf("%w: %s header does not match event_type", ErrWebhookVerification, EventHeader)
	}
	return event, nil
}

// ParseWebhook is VerifyAndParse with a one-off handler.
func ParseWebhook(body []byte, header http.Header, secret string) (*WebhookEvent, error) {
	return WebhookHandler{Secret: secret}.VerifyAndParse(body, header)
}
