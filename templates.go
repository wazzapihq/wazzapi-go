package wazzapi

import (
	"context"
	"net/http"
)

type BuiltinVariableInfo struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Example     string `json:"example"`
}

type BuiltinVariablesResponse struct {
	Variables []BuiltinVariableInfo `json:"variables"`
}

type TemplateCreateRequest struct {
	Name      string  `json:"name"`
	Content   string  `json:"content"`
	Category  *string `json:"category,omitempty"`
	MediaType *string `json:"media_type,omitempty"`
	MediaURL  *string `json:"media_url,omitempty"`
}

type TemplateItem struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	Category         string   `json:"category"`
	Content          string   `json:"content"`
	Variables        []string `json:"variables"`
	BuiltinVariables []string `json:"builtin_variables"`
	CustomVariables  []string `json:"custom_variables"`
	MediaType        *string  `json:"media_type,omitempty"`
	MediaURL         *string  `json:"media_url,omitempty"`
	TimesUsed        int      `json:"times_used"`
	LastUsedAt       *Time    `json:"last_used_at,omitempty"`
	CreatedAt        Time     `json:"created_at"`
}

type TemplateListResponse struct {
	Data       []TemplateItem `json:"data"`
	Pagination Object         `json:"pagination"`
}

type TemplatePreviewRequest struct {
	Content         *string `json:"content,omitempty"`
	TemplateID      *string `json:"template_id,omitempty"`
	CustomVariables Object  `json:"custom_variables,omitempty"`
	ContactID       *string `json:"contact_id,omitempty"`
}

type TemplatePreviewResponse struct {
	Preview          string   `json:"preview"`
	AllVariables     []string `json:"all_variables"`
	BuiltinVariables []string `json:"builtin_variables"`
	CustomVariables  []string `json:"custom_variables"`
	MissingVariables []string `json:"missing_variables"`
}

type TemplateResponse struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	Category         string   `json:"category"`
	Content          string   `json:"content"`
	Variables        []string `json:"variables"`
	BuiltinVariables []string `json:"builtin_variables"`
	CustomVariables  []string `json:"custom_variables"`
	MediaType        *string  `json:"media_type,omitempty"`
	MediaURL         *string  `json:"media_url,omitempty"`
	IsActive         bool     `json:"is_active"`
	TimesUsed        int      `json:"times_used"`
	LastUsedAt       *Time    `json:"last_used_at,omitempty"`
	CreatedAt        Time     `json:"created_at"`
	UpdatedAt        Time     `json:"updated_at"`
}

type TemplateUpdateRequest struct {
	Name      *string `json:"name,omitempty"`
	Content   *string `json:"content,omitempty"`
	Category  *string `json:"category,omitempty"`
	IsActive  *bool   `json:"is_active,omitempty"`
	MediaType *string `json:"media_type,omitempty"`
	MediaURL  *string `json:"media_url,omitempty"`
}

type ListTemplatesOptions struct {
	Limit     int    `url:"limit"`
	Offset    int    `url:"offset"`
	Category  string `url:"category"`
	Search    string `url:"search"`
	SortBy    string `url:"sort_by"`
	SortOrder string `url:"sort_order"`
}

// TemplatesService manages message templates and previews their variables.
type TemplatesService struct{ client *Client }

func (s *TemplatesService) BuiltinVariables(ctx context.Context) (*BuiltinVariablesResponse, error) {
	return send[BuiltinVariablesResponse](ctx, s.client, http.MethodGet, "/api/v1/templates/builtin-variables", nil, nil)
}

func (s *TemplatesService) List(ctx context.Context, opts *ListTemplatesOptions) (*TemplateListResponse, error) {
	return send[TemplateListResponse](ctx, s.client, http.MethodGet, "/api/v1/templates", query(opts), nil)
}

func (s *TemplatesService) Create(ctx context.Context, req TemplateCreateRequest) (*TemplateResponse, error) {
	return send[TemplateResponse](ctx, s.client, http.MethodPost, "/api/v1/templates", nil, req)
}

func (s *TemplatesService) Get(ctx context.Context, templateID string) (*TemplateResponse, error) {
	return send[TemplateResponse](ctx, s.client, http.MethodGet, "/api/v1/templates/{template_id}", nil, nil, "template_id", templateID)
}

func (s *TemplatesService) Update(ctx context.Context, templateID string, req TemplateUpdateRequest) (*TemplateResponse, error) {
	return send[TemplateResponse](ctx, s.client, http.MethodPatch, "/api/v1/templates/{template_id}", nil, req, "template_id", templateID)
}

func (s *TemplatesService) Delete(ctx context.Context, templateID string) error {
	_, err := send[Object](ctx, s.client, http.MethodDelete, "/api/v1/templates/{template_id}", nil, nil, "template_id", templateID)
	return err
}

// Preview renders a template with its variables.
func (s *TemplatesService) Preview(ctx context.Context, req TemplatePreviewRequest) (*TemplatePreviewResponse, error) {
	return send[TemplatePreviewResponse](ctx, s.client, http.MethodPost, "/api/v1/templates/preview", nil, req)
}
