package wazzapi

import (
	"context"
	"net/http"
)

type GroupListItem struct {
	ID                string  `json:"id"`
	Name              string  `json:"name"`
	Description       *string `json:"description,omitempty"`
	Owner             *string `json:"owner,omitempty"`
	ParticipantsCount int     `json:"participants_count"`
}

type GroupListResponse struct {
	Groups []GroupListItem `json:"groups"`
	Total  int             `json:"total"`
}

type GroupDetailResponse struct {
	ID                string  `json:"id"`
	Name              string  `json:"name"`
	Description       *string `json:"description,omitempty"`
	Owner             *string `json:"owner,omitempty"`
	ParticipantsCount int     `json:"participants_count"`
}

type GroupParticipantItem struct {
	ID           string `json:"id"`
	IsAdmin      bool   `json:"is_admin"`
	IsSuperAdmin bool   `json:"is_super_admin"`
}

type GroupParticipantsResponse struct {
	Participants []GroupParticipantItem `json:"participants"`
}

type GroupOperationResponseModel struct {
	Success bool   `json:"success"`
	Details string `json:"details"`
}

type CreateGroupRequest struct {
	SessionName  string   `json:"session_name"`
	Name         string   `json:"name"`
	Participants []string `json:"participants"`
}

type CreateGroupResponseModel struct {
	Success      bool    `json:"success"`
	JID          string  `json:"jid"`
	Name         string  `json:"name"`
	OwnerJID     *string `json:"owner_jid,omitempty"`
	GroupCreated *string `json:"group_created,omitempty"`
}

type SendGroupTextRequest struct {
	SessionName string  `json:"session_name"`
	GroupJID    string  `json:"group_jid"`
	Text        string  `json:"text"`
	MessageID   *string `json:"message_id,omitempty"`
}

type SendGroupMediaRequest struct {
	SessionName string  `json:"session_name"`
	GroupJID    string  `json:"group_jid"`
	MediaURL    string  `json:"media_url"`
	MediaType   string  `json:"media_type"`
	Caption     *string `json:"caption,omitempty"`
	Filename    *string `json:"filename,omitempty"`
}

type SendGroupResponse struct {
	Success   bool    `json:"success"`
	MessageID string  `json:"message_id"`
	Status    string  `json:"status"`
	RunID     *string `json:"run_id,omitempty"`
}

type UpdateParticipantsRequest struct {
	SessionName  string   `json:"session_name"`
	GroupJID     string   `json:"group_jid"`
	Action       string   `json:"action"`
	Participants []string `json:"participants"`
}

type GroupInviteLinkResponseModel struct {
	Success    bool   `json:"success"`
	InviteLink string `json:"invite_link"`
}

type GroupInviteInfoResponseModel struct {
	Success      bool    `json:"success"`
	JID          string  `json:"jid"`
	Name         string  `json:"name"`
	Participants int     `json:"participants"`
	OwnerJID     *string `json:"owner_jid,omitempty"`
}

type InviteInfoRequest struct {
	SessionName string `json:"session_name"`
	InviteLink  string `json:"invite_link"`
}

type JoinGroupRequest struct {
	SessionName string `json:"session_name"`
	InviteLink  string `json:"invite_link"`
}

type SetGroupNameRequest struct {
	SessionName string `json:"session_name"`
	Name        string `json:"name"`
}

type SetGroupTopicRequest struct {
	SessionName string `json:"session_name"`
	Topic       string `json:"topic"`
}

type SetGroupPhotoRequest struct {
	SessionName  string `json:"session_name"`
	ImageDataURI string `json:"image_data_uri"`
}

type SetGroupAnnounceRequest struct {
	SessionName string `json:"session_name"`
	Announce    bool   `json:"announce"`
}

type SetGroupLockedRequest struct {
	SessionName string `json:"session_name"`
	Locked      bool   `json:"locked"`
}

type SetGroupEphemeralRequest struct {
	SessionName string `json:"session_name"`
	Duration    string `json:"duration"`
}

type ListGroupsOptions struct {
	SessionName string `url:"session_name"`
	Limit       int    `url:"limit"`
	Offset      int    `url:"offset"`
}

type GroupSessionOptions struct {
	SessionName string `url:"session_name"`
}

type GroupParticipantOptions struct {
	SessionName    string `url:"session_name"`
	ParticipantJID string `url:"participant_jid"`
}

// GroupsService manages WhatsApp groups: listing, membership, settings, invite links, and group messages.
type GroupsService struct{ client *Client }

func (s *GroupsService) List(ctx context.Context, opts ListGroupsOptions) (*GroupListResponse, error) {
	return send[GroupListResponse](ctx, s.client, http.MethodGet, "/api/v1/groups", query(opts), nil)
}

func (s *GroupsService) Get(ctx context.Context, groupJID string, opts GroupSessionOptions) (*GroupDetailResponse, error) {
	return send[GroupDetailResponse](ctx, s.client, http.MethodGet, "/api/v1/groups/{group_jid}", query(opts), nil, "group_jid", groupJID)
}

func (s *GroupsService) GetParticipants(ctx context.Context, groupJID string, opts GroupSessionOptions) (*GroupParticipantsResponse, error) {
	return send[GroupParticipantsResponse](ctx, s.client, http.MethodGet, "/api/v1/groups/{group_jid}/participants", query(opts), nil, "group_jid", groupJID)
}

func (s *GroupsService) Create(ctx context.Context, req CreateGroupRequest) (*CreateGroupResponseModel, error) {
	return send[CreateGroupResponseModel](ctx, s.client, http.MethodPost, "/api/v1/groups/create", nil, req)
}

func (s *GroupsService) SendText(ctx context.Context, req SendGroupTextRequest) (*SendGroupResponse, error) {
	return send[SendGroupResponse](ctx, s.client, http.MethodPost, "/api/v1/groups/send", nil, req)
}

func (s *GroupsService) SendMedia(ctx context.Context, req SendGroupMediaRequest) (*SendGroupResponse, error) {
	return send[SendGroupResponse](ctx, s.client, http.MethodPost, "/api/v1/groups/send/media", nil, req)
}

func (s *GroupsService) UpdateParticipants(ctx context.Context, req UpdateParticipantsRequest) (*GroupOperationResponseModel, error) {
	return send[GroupOperationResponseModel](ctx, s.client, http.MethodPost, "/api/v1/groups/participants", nil, req)
}

func (s *GroupsService) AddParticipant(ctx context.Context, groupJID string, opts GroupParticipantOptions) (*GroupOperationResponseModel, error) {
	return send[GroupOperationResponseModel](ctx, s.client, http.MethodPost, "/api/v1/groups/{group_jid}/participants/add", query(opts), nil, "group_jid", groupJID)
}

func (s *GroupsService) RemoveParticipant(ctx context.Context, groupJID string, opts GroupParticipantOptions) (*GroupOperationResponseModel, error) {
	return send[GroupOperationResponseModel](ctx, s.client, http.MethodPost, "/api/v1/groups/{group_jid}/participants/remove", query(opts), nil, "group_jid", groupJID)
}

func (s *GroupsService) GetInviteLink(ctx context.Context, groupJID string, opts GroupSessionOptions) (*GroupInviteLinkResponseModel, error) {
	return send[GroupInviteLinkResponseModel](ctx, s.client, http.MethodPost, "/api/v1/groups/{group_jid}/invite-link", query(opts), nil, "group_jid", groupJID)
}

func (s *GroupsService) GetInviteInfo(ctx context.Context, req InviteInfoRequest) (*GroupInviteInfoResponseModel, error) {
	return send[GroupInviteInfoResponseModel](ctx, s.client, http.MethodPost, "/api/v1/groups/invite-info", nil, req)
}

func (s *GroupsService) Join(ctx context.Context, req JoinGroupRequest) (*GroupOperationResponseModel, error) {
	return send[GroupOperationResponseModel](ctx, s.client, http.MethodPost, "/api/v1/groups/join", nil, req)
}

func (s *GroupsService) Leave(ctx context.Context, groupJID string, opts GroupSessionOptions) (*GroupOperationResponseModel, error) {
	return send[GroupOperationResponseModel](ctx, s.client, http.MethodPost, "/api/v1/groups/{group_jid}/leave", query(opts), nil, "group_jid", groupJID)
}

func (s *GroupsService) SetName(ctx context.Context, groupJID string, req SetGroupNameRequest) (*GroupOperationResponseModel, error) {
	return send[GroupOperationResponseModel](ctx, s.client, http.MethodPost, "/api/v1/groups/{group_jid}/name", nil, req, "group_jid", groupJID)
}

func (s *GroupsService) SetTopic(ctx context.Context, groupJID string, req SetGroupTopicRequest) (*GroupOperationResponseModel, error) {
	return send[GroupOperationResponseModel](ctx, s.client, http.MethodPost, "/api/v1/groups/{group_jid}/topic", nil, req, "group_jid", groupJID)
}

func (s *GroupsService) SetPhoto(ctx context.Context, groupJID string, req SetGroupPhotoRequest) (*GroupOperationResponseModel, error) {
	return send[GroupOperationResponseModel](ctx, s.client, http.MethodPost, "/api/v1/groups/{group_jid}/photo", nil, req, "group_jid", groupJID)
}

func (s *GroupsService) RemovePhoto(ctx context.Context, groupJID string, opts GroupSessionOptions) (*GroupOperationResponseModel, error) {
	return send[GroupOperationResponseModel](ctx, s.client, http.MethodDelete, "/api/v1/groups/{group_jid}/photo", query(opts), nil, "group_jid", groupJID)
}

func (s *GroupsService) SetAnnounce(ctx context.Context, groupJID string, req SetGroupAnnounceRequest) (*GroupOperationResponseModel, error) {
	return send[GroupOperationResponseModel](ctx, s.client, http.MethodPost, "/api/v1/groups/{group_jid}/announce", nil, req, "group_jid", groupJID)
}

func (s *GroupsService) SetLocked(ctx context.Context, groupJID string, req SetGroupLockedRequest) (*GroupOperationResponseModel, error) {
	return send[GroupOperationResponseModel](ctx, s.client, http.MethodPost, "/api/v1/groups/{group_jid}/locked", nil, req, "group_jid", groupJID)
}

func (s *GroupsService) SetEphemeral(ctx context.Context, groupJID string, req SetGroupEphemeralRequest) (*GroupOperationResponseModel, error) {
	return send[GroupOperationResponseModel](ctx, s.client, http.MethodPost, "/api/v1/groups/{group_jid}/ephemeral", nil, req, "group_jid", groupJID)
}
