package wazzapi

import (
	"context"
	"net/http"
)

type ConversationLabelItem struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Color *string `json:"color,omitempty"`
}

type ConversationItem struct {
	ID                       string                  `json:"id"`
	WhatsAppAccountID        string                  `json:"whatsapp_account_id"`
	ContactID                *string                 `json:"contact_id,omitempty"`
	RemoteJID                *string                 `json:"remote_jid,omitempty"`
	PhoneNumber              *string                 `json:"phone_number,omitempty"`
	IsGroup                  *bool                   `json:"is_group,omitempty"`
	GroupSubject             *string                 `json:"group_subject,omitempty"`
	Status                   string                  `json:"status"`
	AssigneeUserID           *string                 `json:"assignee_user_id,omitempty"`
	AgentPaused              *bool                   `json:"agent_paused,omitempty"`
	Subject                  *string                 `json:"subject,omitempty"`
	LastMessagePreview       *string                 `json:"last_message_preview,omitempty"`
	LastMessageAt            *Time                   `json:"last_message_at,omitempty"`
	LastInboundAt            *Time                   `json:"last_inbound_at,omitempty"`
	LastOutboundAt           *Time                   `json:"last_outbound_at,omitempty"`
	UnreadCount              int                     `json:"unread_count"`
	Archived                 *bool                   `json:"archived,omitempty"`
	ArchivedAt               *Time                   `json:"archived_at,omitempty"`
	MutedUntil               *Time                   `json:"muted_until,omitempty"`
	MarkedUnread             *bool                   `json:"marked_unread,omitempty"`
	CreatedAt                Time                    `json:"created_at"`
	UpdatedAt                Time                    `json:"updated_at"`
	ContactName              *string                 `json:"contact_name,omitempty"`
	ContactWhatsappName      *string                 `json:"contact_whatsapp_name,omitempty"`
	ContactProfilePictureURL *string                 `json:"contact_profile_picture_url,omitempty"`
	DisplayName              *string                 `json:"display_name,omitempty"`
	Pinned                   *bool                   `json:"pinned,omitempty"`
	ChatGroupID              *string                 `json:"chat_group_id,omitempty"`
	Labels                   []ConversationLabelItem `json:"labels,omitempty"`
}

type ConversationListResponse struct {
	Conversations []ConversationItem `json:"conversations"`
	NextCursor    *string            `json:"next_cursor,omitempty"`
	HasMore       bool               `json:"has_more"`
	Limit         int                `json:"limit"`
	ArchivedCount *int               `json:"archived_count,omitempty"`
}

type ConversationUpdateRequest struct {
	Status         *string  `json:"status,omitempty"`
	AssigneeUserID *string  `json:"assignee_user_id,omitempty"`
	ClearAssignee  *bool    `json:"clear_assignee,omitempty"`
	MarkRead       *bool    `json:"mark_read,omitempty"`
	Archived       *bool    `json:"archived,omitempty"`
	MutedUntil     *Time    `json:"muted_until,omitempty"`
	MarkedUnread   *bool    `json:"marked_unread,omitempty"`
	AgentPaused    *bool    `json:"agent_paused,omitempty"`
	Pinned         *bool    `json:"pinned,omitempty"`
	ChatGroupID    *string  `json:"chat_group_id,omitempty"`
	ClearChatGroup *bool    `json:"clear_chat_group,omitempty"`
	LabelIDs       []string `json:"label_ids,omitempty"`
	ContactID      *string  `json:"contact_id,omitempty"`
}

type ConversationMessageItem struct {
	ID                string  `json:"id"`
	Direction         string  `json:"direction"`
	Content           string  `json:"content"`
	Status            string  `json:"status"`
	MessageType       string  `json:"message_type"`
	PhoneNumber       string  `json:"phone_number"`
	Source            *string `json:"source,omitempty"`
	MediaType         *string `json:"media_type,omitempty"`
	MediaURL          *string `json:"media_url,omitempty"`
	MediaFilename     *string `json:"media_filename,omitempty"`
	MediaMimetype     *string `json:"media_mimetype,omitempty"`
	WhatsAppMessageID *string `json:"whatsapp_message_id,omitempty"`
	Payload           Object  `json:"payload,omitempty"`
	SenderName        *string `json:"sender_name,omitempty"`
	ChatType          *string `json:"chat_type,omitempty"`
	GroupJID          *string `json:"group_jid,omitempty"`
	GroupName         *string `json:"group_name,omitempty"`
	CreatedAt         Time    `json:"created_at"`
	SentAt            *Time   `json:"sent_at,omitempty"`
	DeliveredAt       *Time   `json:"delivered_at,omitempty"`
	ReadAt            *Time   `json:"read_at,omitempty"`
	ReplyToMessageID  *string `json:"reply_to_message_id,omitempty"`
	ReplyToWhatsappID *string `json:"reply_to_whatsapp_id,omitempty"`
	QuotePreview      *string `json:"quote_preview,omitempty"`
	QuoteMessageType  *string `json:"quote_message_type,omitempty"`
	QuoteSenderLabel  *string `json:"quote_sender_label,omitempty"`
	QuoteDelivered    *bool   `json:"quote_delivered,omitempty"`
	StarredAt         *Time   `json:"starred_at,omitempty"`
	Reactions         Object  `json:"reactions,omitempty"`
	DeletedAt         *Time   `json:"deleted_at,omitempty"`
	EditedAt          *Time   `json:"edited_at,omitempty"`
}

type ConversationMessageListResponse struct {
	Messages     []ConversationMessageItem `json:"messages"`
	NextCursor   *string                   `json:"next_cursor,omitempty"`
	HasMore      bool                      `json:"has_more"`
	Limit        int                       `json:"limit"`
	HasMoreOlder *bool                     `json:"has_more_older,omitempty"`
	HasMoreNewer *bool                     `json:"has_more_newer,omitempty"`
	OlderCursor  *string                   `json:"older_cursor,omitempty"`
	NewerCursor  *string                   `json:"newer_cursor,omitempty"`
}

type ConversationMessageSearchHit struct {
	MessageID   string  `json:"message_id"`
	Snippet     string  `json:"snippet"`
	MatchRanges [][]int `json:"match_ranges"`
	Direction   string  `json:"direction"`
	CreatedAt   Time    `json:"created_at"`
	MessageType string  `json:"message_type"`
}

type ConversationMessageSearchResponse struct {
	Messages []ConversationMessageSearchHit `json:"messages"`
	Limit    int                            `json:"limit"`
}

type ConversationReplyRequest struct {
	Content           *string `json:"content,omitempty"`
	Caption           *string `json:"caption,omitempty"`
	MessageType       *string `json:"message_type,omitempty"`
	MediaURL          *string `json:"media_url,omitempty"`
	MediaBase64       *string `json:"media_base64,omitempty"`
	MediaUploadID     *string `json:"media_upload_id,omitempty"`
	MediaType         *string `json:"media_type,omitempty"`
	Filename          *string `json:"filename,omitempty"`
	Mimetype          *string `json:"mimetype,omitempty"`
	WhatsAppAccountID *string `json:"whatsapp_account_id,omitempty"`
	ReplyToMessageID  *string `json:"reply_to_message_id,omitempty"`
	ReplyToWhatsappID *string `json:"reply_to_whatsapp_id,omitempty"`
}

type ConversationReplyResponse struct {
	Success        bool    `json:"success"`
	MessageID      string  `json:"message_id"`
	ConversationID string  `json:"conversation_id"`
	Status         string  `json:"status"`
	MessageType    *string `json:"message_type,omitempty"`
	QuoteDelivered *bool   `json:"quote_delivered,omitempty"`
}

type ConversationClearResponse struct {
	Success         bool   `json:"success"`
	ConversationID  string `json:"conversation_id"`
	DeletedMessages int    `json:"deleted_messages"`
}

type ConversationDeleteResponse struct {
	Success         bool   `json:"success"`
	ConversationID  string `json:"conversation_id"`
	DeletedMessages int    `json:"deleted_messages"`
}

type ListConversationsOptions struct {
	Limit             int    `url:"limit"`
	Cursor            string `url:"cursor"`
	Status            string `url:"status"`
	WhatsAppAccountID string `url:"whatsapp_account_id"`
	AssigneeUserID    string `url:"assignee_user_id"`
	Search            string `url:"search"`
	Pinned            *bool  `url:"pinned"`
	ChatGroupID       string `url:"chat_group_id"`
	LabelID           string `url:"label_id"`
	Archived          *bool  `url:"archived"`
	Unread            *bool  `url:"unread"`
	IsGroup           *bool  `url:"is_group"`
}

type ListConversationMessagesOptions struct {
	Limit     int    `url:"limit"`
	Cursor    string `url:"cursor"`
	Direction string `url:"direction"`
}

type SearchConversationMessagesOptions struct {
	Q     string `url:"q"`
	Limit int    `url:"limit"`
}

// ConversationsService manages inbox conversations, their messages, and replies.
type ConversationsService struct{ client *Client }

func (s *ConversationsService) List(ctx context.Context, opts *ListConversationsOptions) (*ConversationListResponse, error) {
	return send[ConversationListResponse](ctx, s.client, http.MethodGet, "/api/v1/conversations", query(opts), nil)
}

func (s *ConversationsService) Get(ctx context.Context, conversationID string) (*ConversationItem, error) {
	return send[ConversationItem](ctx, s.client, http.MethodGet, "/api/v1/conversations/{conversation_id}", nil, nil, "conversation_id", conversationID)
}

func (s *ConversationsService) Update(ctx context.Context, conversationID string, req ConversationUpdateRequest) (*ConversationItem, error) {
	return send[ConversationItem](ctx, s.client, http.MethodPatch, "/api/v1/conversations/{conversation_id}", nil, req, "conversation_id", conversationID)
}

func (s *ConversationsService) ListMessages(ctx context.Context, conversationID string, opts *ListConversationMessagesOptions) (*ConversationMessageListResponse, error) {
	return send[ConversationMessageListResponse](ctx, s.client, http.MethodGet, "/api/v1/conversations/{conversation_id}/messages", query(opts), nil, "conversation_id", conversationID)
}

func (s *ConversationsService) SearchMessages(ctx context.Context, conversationID string, opts SearchConversationMessagesOptions) (*ConversationMessageSearchResponse, error) {
	return send[ConversationMessageSearchResponse](ctx, s.client, http.MethodGet, "/api/v1/conversations/{conversation_id}/messages/search", query(opts), nil, "conversation_id", conversationID)
}

// ClearMessages deletes the messages of a conversation and keeps the conversation.
func (s *ConversationsService) ClearMessages(ctx context.Context, conversationID string) (*ConversationClearResponse, error) {
	return send[ConversationClearResponse](ctx, s.client, http.MethodDelete, "/api/v1/conversations/{conversation_id}/messages", nil, nil, "conversation_id", conversationID)
}

func (s *ConversationsService) Delete(ctx context.Context, conversationID string) (*ConversationDeleteResponse, error) {
	return send[ConversationDeleteResponse](ctx, s.client, http.MethodDelete, "/api/v1/conversations/{conversation_id}", nil, nil, "conversation_id", conversationID)
}

func (s *ConversationsService) Reply(ctx context.Context, conversationID string, req ConversationReplyRequest) (*ConversationReplyResponse, error) {
	return send[ConversationReplyResponse](ctx, s.client, http.MethodPost, "/api/v1/conversations/{conversation_id}/reply", nil, req, "conversation_id", conversationID)
}
