package wazzapi

import (
	"context"
	"net/http"
)

type ContactItem struct {
	ID                string   `json:"id"`
	PhoneNumber       string   `json:"phone_number"`
	Name              *string  `json:"name,omitempty"`
	Email             *string  `json:"email,omitempty"`
	WhatsAppName      *string  `json:"whatsapp_name,omitempty"`
	ProfilePictureURL *string  `json:"profile_picture_url,omitempty"`
	Source            string   `json:"source"`
	SourceDetails     *string  `json:"source_details,omitempty"`
	IsOptedOut        bool     `json:"is_opted_out"`
	Tags              []string `json:"tags"`
	LastMessageAt     *Time    `json:"last_message_at,omitempty"`
	CreatedAt         Time     `json:"created_at"`
}

type ContactListResponse struct {
	Contacts []ContactItem `json:"contacts"`
	Total    int           `json:"total"`
	Limit    int           `json:"limit"`
	Offset   int           `json:"offset"`
}

type ContactResponse struct {
	ID                string   `json:"id"`
	PhoneNumber       string   `json:"phone_number"`
	Name              *string  `json:"name,omitempty"`
	Email             *string  `json:"email,omitempty"`
	WhatsAppName      *string  `json:"whatsapp_name,omitempty"`
	ProfilePictureURL *string  `json:"profile_picture_url,omitempty"`
	CustomFields      Object   `json:"custom_fields,omitempty"`
	Source            string   `json:"source"`
	SourceDetails     *string  `json:"source_details,omitempty"`
	IsOptedOut        bool     `json:"is_opted_out"`
	OptedOutAt        *Time    `json:"opted_out_at,omitempty"`
	Tags              []string `json:"tags"`
	LastMessageAt     *Time    `json:"last_message_at,omitempty"`
	CreatedAt         Time     `json:"created_at"`
	UpdatedAt         Time     `json:"updated_at"`
}

type ContactCreateRequest struct {
	PhoneNumber  string   `json:"phone_number"`
	Name         *string  `json:"name,omitempty"`
	Email        *string  `json:"email,omitempty"`
	Tags         []string `json:"tags,omitempty"`
	CustomFields Object   `json:"custom_fields,omitempty"`
}

type ContactUpdateRequest struct {
	Name         *string  `json:"name,omitempty"`
	Email        *string  `json:"email,omitempty"`
	Tags         []string `json:"tags,omitempty"`
	CustomFields Object   `json:"custom_fields,omitempty"`
	IsOptedOut   *bool    `json:"is_opted_out,omitempty"`
}

type ContactGroupItem struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	MemberCount int     `json:"member_count"`
	CreatedAt   Time    `json:"created_at"`
}

type ContactGroupListResponse struct {
	Groups []ContactGroupItem `json:"groups"`
	Total  int                `json:"total"`
	Limit  int                `json:"limit"`
	Offset int                `json:"offset"`
}

type ContactGroupCreateRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
}

type ContactGroupUpdateRequest struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
}

type ContactGroupMembersResponse struct {
	Group    ContactGroupItem `json:"group"`
	Contacts []ContactItem    `json:"contacts"`
	Total    int              `json:"total"`
	Limit    int              `json:"limit"`
	Offset   int              `json:"offset"`
}

type AddToGroupRequest struct {
	ContactIDs []string `json:"contact_ids"`
}

type RemoveFromGroupRequest struct {
	ContactIDs []string `json:"contact_ids"`
}

type AddToGroupResponse struct {
	Success     bool `json:"success"`
	Added       int  `json:"added"`
	MemberCount int  `json:"member_count"`
}

type BulkDeleteRequest struct {
	ContactIDs []string `json:"contact_ids"`
}

type BulkDeleteResponse struct {
	Success bool `json:"success"`
	Deleted int  `json:"deleted"`
}

type CSVImportRequest struct {
	CSVContent     string `json:"csv_content"`
	SkipDuplicates *bool  `json:"skip_duplicates,omitempty"`
}

type CSVImportResponse struct {
	Success       bool     `json:"success"`
	Imported      int      `json:"imported"`
	Updated       int      `json:"updated"`
	Errors        []Object `json:"errors"`
	RowsProcessed int      `json:"rows_processed"`
}

type CSVExportResponse struct {
	CSVData  string `json:"csv_data"`
	Count    int    `json:"count"`
	Filename string `json:"filename"`
}

type ContactSyncRequest struct {
	WhatsAppAccountID string  `json:"whatsapp_account_id"`
	SyncType          *string `json:"sync_type,omitempty"`
}

type ContactSyncResponse struct {
	Success bool    `json:"success"`
	JobID   *string `json:"job_id,omitempty"`
	Message string  `json:"message"`
	Status  *string `json:"status,omitempty"`
}

type ContactSyncStatusResponse struct {
	AccountID           string  `json:"account_id"`
	AccountName         string  `json:"account_name"`
	LastSyncAt          *Time   `json:"last_sync_at,omitempty"`
	LastSyncStatus      *string `json:"last_sync_status,omitempty"`
	ContactsSyncedCount int     `json:"contacts_synced_count"`
	CanSync             bool    `json:"can_sync"`
}

type ContactSyncHistoryItem struct {
	ID            string  `json:"id"`
	AccountID     string  `json:"account_id"`
	AccountName   string  `json:"account_name"`
	SyncType      string  `json:"sync_type"`
	Status        string  `json:"status"`
	ContactsCount int     `json:"contacts_count"`
	StartedAt     Time    `json:"started_at"`
	CompletedAt   *Time   `json:"completed_at,omitempty"`
	ErrorMessage  *string `json:"error_message,omitempty"`
}

type ContactSyncHistoryResponse struct {
	History []ContactSyncHistoryItem `json:"history"`
	Total   int                      `json:"total"`
}

type ContactProfilePictureResponse struct {
	ContactID         string  `json:"contact_id"`
	PhoneNumber       string  `json:"phone_number"`
	URL               string  `json:"url"`
	PictureID         *string `json:"picture_id,omitempty"`
	PictureType       *string `json:"picture_type,omitempty"`
	Preview           bool    `json:"preview"`
	WhatsAppAccountID string  `json:"whatsapp_account_id"`
	Cached            *bool   `json:"cached,omitempty"`
}

// BinaryResponse is a raw response body, such as a profile picture image.
type BinaryResponse struct {
	Content     []byte
	ContentType string
}

type ListContactsOptions struct {
	Limit     int    `url:"limit"`
	Offset    int    `url:"offset"`
	Search    string `url:"search"`
	Source    string `url:"source"`
	GroupID   string `url:"group_id"`
	SortBy    string `url:"sort_by"`
	SortOrder string `url:"sort_order"`
}

type ListContactGroupsOptions struct {
	Limit  int `url:"limit"`
	Offset int `url:"offset"`
}

type GetContactGroupOptions struct {
	Limit  int `url:"limit"`
	Offset int `url:"offset"`
}

type ExportContactsCSVOptions struct {
	GroupID string `url:"group_id"`
	Source  string `url:"source"`
}

type ListContactSyncHistoryOptions struct {
	Limit  int `url:"limit"`
	Offset int `url:"offset"`
}

type GetContactProfilePictureOptions struct {
	WhatsAppAccountID string `url:"whatsapp_account_id"`
	Preview           *bool  `url:"preview"`
}

type GetContactProfilePictureImageOptions struct {
	WhatsAppAccountID string `url:"whatsapp_account_id"`
	Preview           *bool  `url:"preview"`
	Proxy             *bool  `url:"proxy"`
}

// ContactsService manages contacts, contact groups, CSV import and export,
// contact sync, and profile pictures.
type ContactsService struct{ client *Client }

func (s *ContactsService) List(ctx context.Context, opts *ListContactsOptions) (*ContactListResponse, error) {
	return send[ContactListResponse](ctx, s.client, http.MethodGet, "/api/v1/contacts", query(opts), nil)
}

func (s *ContactsService) Create(ctx context.Context, req ContactCreateRequest) (*ContactResponse, error) {
	return send[ContactResponse](ctx, s.client, http.MethodPost, "/api/v1/contacts", nil, req)
}

func (s *ContactsService) BulkDelete(ctx context.Context, req BulkDeleteRequest) (*BulkDeleteResponse, error) {
	return send[BulkDeleteResponse](ctx, s.client, http.MethodPost, "/api/v1/contacts/bulk-delete", nil, req)
}

func (s *ContactsService) ListGroups(ctx context.Context, opts *ListContactGroupsOptions) (*ContactGroupListResponse, error) {
	return send[ContactGroupListResponse](ctx, s.client, http.MethodGet, "/api/v1/contacts/groups", query(opts), nil)
}

func (s *ContactsService) CreateGroup(ctx context.Context, req ContactGroupCreateRequest) (*ContactGroupItem, error) {
	return send[ContactGroupItem](ctx, s.client, http.MethodPost, "/api/v1/contacts/groups", nil, req)
}

// GetGroup returns a group with one page of its members.
func (s *ContactsService) GetGroup(ctx context.Context, groupID string, opts *GetContactGroupOptions) (*ContactGroupMembersResponse, error) {
	return send[ContactGroupMembersResponse](ctx, s.client, http.MethodGet, "/api/v1/contacts/groups/{group_id}", query(opts), nil, "group_id", groupID)
}

func (s *ContactsService) UpdateGroup(ctx context.Context, groupID string, req ContactGroupUpdateRequest) (*ContactGroupItem, error) {
	return send[ContactGroupItem](ctx, s.client, http.MethodPatch, "/api/v1/contacts/groups/{group_id}", nil, req, "group_id", groupID)
}

func (s *ContactsService) DeleteGroup(ctx context.Context, groupID string) error {
	_, err := send[Object](ctx, s.client, http.MethodDelete, "/api/v1/contacts/groups/{group_id}", nil, nil, "group_id", groupID)
	return err
}

func (s *ContactsService) AddToGroup(ctx context.Context, groupID string, req AddToGroupRequest) (*AddToGroupResponse, error) {
	return send[AddToGroupResponse](ctx, s.client, http.MethodPost, "/api/v1/contacts/groups/{group_id}/members", nil, req, "group_id", groupID)
}

func (s *ContactsService) RemoveFromGroup(ctx context.Context, groupID string, req RemoveFromGroupRequest) (*AddToGroupResponse, error) {
	return send[AddToGroupResponse](ctx, s.client, http.MethodDelete, "/api/v1/contacts/groups/{group_id}/members", nil, req, "group_id", groupID)
}

func (s *ContactsService) ImportCSV(ctx context.Context, req CSVImportRequest) (*CSVImportResponse, error) {
	return send[CSVImportResponse](ctx, s.client, http.MethodPost, "/api/v1/contacts/import/csv", nil, req)
}

func (s *ContactsService) ExportCSV(ctx context.Context, opts *ExportContactsCSVOptions) (*CSVExportResponse, error) {
	return send[CSVExportResponse](ctx, s.client, http.MethodGet, "/api/v1/contacts/export/csv", query(opts), nil)
}

func (s *ContactsService) Sync(ctx context.Context, req ContactSyncRequest) (*ContactSyncResponse, error) {
	return send[ContactSyncResponse](ctx, s.client, http.MethodPost, "/api/v1/contacts/sync", nil, req)
}

func (s *ContactsService) SyncStatus(ctx context.Context) ([]ContactSyncStatusResponse, error) {
	out, err := send[[]ContactSyncStatusResponse](ctx, s.client, http.MethodGet, "/api/v1/contacts/sync/status", nil, nil)
	if err != nil {
		return nil, err
	}
	return *out, nil
}

func (s *ContactsService) SyncHistory(ctx context.Context, opts *ListContactSyncHistoryOptions) (*ContactSyncHistoryResponse, error) {
	return send[ContactSyncHistoryResponse](ctx, s.client, http.MethodGet, "/api/v1/contacts/sync/history", query(opts), nil)
}

// ImportTemplate returns the CSV import template as an open object.
func (s *ContactsService) ImportTemplate(ctx context.Context) (Object, error) {
	return sendObject(ctx, s.client, http.MethodGet, "/api/v1/contacts/import/template", nil, nil)
}

func (s *ContactsService) Get(ctx context.Context, contactID string) (*ContactResponse, error) {
	return send[ContactResponse](ctx, s.client, http.MethodGet, "/api/v1/contacts/{contact_id}", nil, nil, "contact_id", contactID)
}

func (s *ContactsService) Update(ctx context.Context, contactID string, req ContactUpdateRequest) (*ContactResponse, error) {
	return send[ContactResponse](ctx, s.client, http.MethodPatch, "/api/v1/contacts/{contact_id}", nil, req, "contact_id", contactID)
}

func (s *ContactsService) Delete(ctx context.Context, contactID string) error {
	_, err := send[Object](ctx, s.client, http.MethodDelete, "/api/v1/contacts/{contact_id}", nil, nil, "contact_id", contactID)
	return err
}

func (s *ContactsService) GetProfilePicture(ctx context.Context, contactID string, opts *GetContactProfilePictureOptions) (*ContactProfilePictureResponse, error) {
	return send[ContactProfilePictureResponse](ctx, s.client, http.MethodGet, "/api/v1/contacts/{contact_id}/profile-picture", query(opts), nil, "contact_id", contactID)
}

// GetProfilePictureImage returns the picture bytes. The request accepts any
// media type, so the response is not decoded as JSON.
func (s *ContactsService) GetProfilePictureImage(ctx context.Context, contactID string, opts *GetContactProfilePictureImageOptions) (*BinaryResponse, error) {
	p, err := path("/api/v1/contacts/{contact_id}/profile-picture/image", "contact_id", contactID)
	if err != nil {
		return nil, err
	}
	resp, err := s.client.Do(ctx, &Request{Method: http.MethodGet, Path: p, Query: query(opts), Header: http.Header{"Accept": {"*/*"}}})
	if err != nil {
		return nil, err
	}
	return &BinaryResponse{Content: resp.Body, ContentType: resp.ContentType()}, nil
}
