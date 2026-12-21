package wazzapi

import (
	"context"
	"net/http"
)

type CampaignCreateRequest struct {
	Name                string   `json:"name"`
	WhatsAppAccountID   string   `json:"whatsapp_account_id"`
	RecipientType       string   `json:"recipient_type"`
	Description         *string  `json:"description,omitempty"`
	TemplateID          *string  `json:"template_id,omitempty"`
	MessageType         *string  `json:"message_type,omitempty"`
	CustomMessage       *string  `json:"custom_message,omitempty"`
	MessagePayload      Object   `json:"message_payload,omitempty"`
	RecipientGroupIDs   []string `json:"recipient_group_ids,omitempty"`
	RecipientContactIDs []string `json:"recipient_contact_ids,omitempty"`
	ScheduledFor        *Time    `json:"scheduled_for,omitempty"`
}

type CampaignUpdateRequest struct {
	Name                *string  `json:"name,omitempty"`
	Description         *string  `json:"description,omitempty"`
	TemplateID          *string  `json:"template_id,omitempty"`
	MessageType         *string  `json:"message_type,omitempty"`
	CustomMessage       *string  `json:"custom_message,omitempty"`
	MessagePayload      Object   `json:"message_payload,omitempty"`
	RecipientType       *string  `json:"recipient_type,omitempty"`
	RecipientGroupIDs   []string `json:"recipient_group_ids,omitempty"`
	RecipientContactIDs []string `json:"recipient_contact_ids,omitempty"`
	ScheduledFor        *Time    `json:"scheduled_for,omitempty"`
}

type CampaignItem struct {
	ID                  string   `json:"id"`
	Name                string   `json:"name"`
	Status              string   `json:"status"`
	RecipientType       string   `json:"recipient_type"`
	TotalRecipients     int      `json:"total_recipients"`
	MessagesSent        int      `json:"messages_sent"`
	MessagesDelivered   int      `json:"messages_delivered"`
	MessagesFailed      int      `json:"messages_failed"`
	WhatsAppAccountID   string   `json:"whatsapp_account_id"`
	MessageType         *string  `json:"message_type,omitempty"`
	RecipientContactIDs []string `json:"recipient_contact_ids,omitempty"`
	ScheduledFor        *Time    `json:"scheduled_for,omitempty"`
	CreatedAt           Time     `json:"created_at"`
}

type CampaignListResponse struct {
	Items  []CampaignItem `json:"items"`
	Total  int            `json:"total"`
	Limit  int            `json:"limit"`
	Offset int            `json:"offset"`
}

type CampaignResponse struct {
	ID                  string   `json:"id"`
	Name                string   `json:"name"`
	Status              string   `json:"status"`
	Description         *string  `json:"description,omitempty"`
	WhatsAppAccountID   string   `json:"whatsapp_account_id"`
	TemplateID          *string  `json:"template_id,omitempty"`
	MessageType         *string  `json:"message_type,omitempty"`
	CustomMessage       *string  `json:"custom_message,omitempty"`
	MessagePayload      Object   `json:"message_payload,omitempty"`
	RecipientType       string   `json:"recipient_type"`
	RecipientGroupIDs   []string `json:"recipient_group_ids,omitempty"`
	RecipientContactIDs []string `json:"recipient_contact_ids,omitempty"`
	TotalRecipients     *int     `json:"total_recipients,omitempty"`
	MessagesSent        *int     `json:"messages_sent,omitempty"`
	MessagesDelivered   *int     `json:"messages_delivered,omitempty"`
	MessagesFailed      *int     `json:"messages_failed,omitempty"`
	ScheduledFor        *Time    `json:"scheduled_for,omitempty"`
	CreatedAt           *Time    `json:"created_at,omitempty"`
	UpdatedAt           *Time    `json:"updated_at,omitempty"`
}

type CampaignActionResponse struct {
	Success    bool   `json:"success"`
	CampaignID string `json:"campaign_id"`
	Status     string `json:"status"`
}

type CampaignExecuteResponse struct {
	Success         bool    `json:"success"`
	CampaignID      string  `json:"campaign_id"`
	Status          string  `json:"status"`
	TotalRecipients int     `json:"total_recipients"`
	JobID           *string `json:"job_id,omitempty"`
}

type ListCampaignsOptions struct {
	Limit  int    `url:"limit"`
	Offset int    `url:"offset"`
	Status string `url:"status"`
}

// CampaignsService manages WhatsApp message campaigns and their lifecycle.
type CampaignsService struct{ client *Client }

func (s *CampaignsService) List(ctx context.Context, opts *ListCampaignsOptions) (*CampaignListResponse, error) {
	return send[CampaignListResponse](ctx, s.client, http.MethodGet, "/api/v1/campaigns", query(opts), nil)
}

func (s *CampaignsService) Create(ctx context.Context, req CampaignCreateRequest) (*CampaignResponse, error) {
	return send[CampaignResponse](ctx, s.client, http.MethodPost, "/api/v1/campaigns", nil, req)
}

func (s *CampaignsService) Get(ctx context.Context, campaignID string) (*CampaignResponse, error) {
	return send[CampaignResponse](ctx, s.client, http.MethodGet, "/api/v1/campaigns/{campaign_id}", nil, nil, "campaign_id", campaignID)
}

func (s *CampaignsService) Update(ctx context.Context, campaignID string, req CampaignUpdateRequest) (*CampaignResponse, error) {
	return send[CampaignResponse](ctx, s.client, http.MethodPatch, "/api/v1/campaigns/{campaign_id}", nil, req, "campaign_id", campaignID)
}

func (s *CampaignsService) Delete(ctx context.Context, campaignID string) error {
	_, err := send[Object](ctx, s.client, http.MethodDelete, "/api/v1/campaigns/{campaign_id}", nil, nil, "campaign_id", campaignID)
	return err
}

func (s *CampaignsService) Execute(ctx context.Context, campaignID string) (*CampaignExecuteResponse, error) {
	return send[CampaignExecuteResponse](ctx, s.client, http.MethodPost, "/api/v1/campaigns/{campaign_id}/execute", nil, nil, "campaign_id", campaignID)
}

func (s *CampaignsService) Pause(ctx context.Context, campaignID string) (*CampaignActionResponse, error) {
	return send[CampaignActionResponse](ctx, s.client, http.MethodPost, "/api/v1/campaigns/{campaign_id}/pause", nil, nil, "campaign_id", campaignID)
}

func (s *CampaignsService) Resume(ctx context.Context, campaignID string) (*CampaignActionResponse, error) {
	return send[CampaignActionResponse](ctx, s.client, http.MethodPost, "/api/v1/campaigns/{campaign_id}/resume", nil, nil, "campaign_id", campaignID)
}

func (s *CampaignsService) Cancel(ctx context.Context, campaignID string) (*CampaignActionResponse, error) {
	return send[CampaignActionResponse](ctx, s.client, http.MethodPost, "/api/v1/campaigns/{campaign_id}/cancel", nil, nil, "campaign_id", campaignID)
}
