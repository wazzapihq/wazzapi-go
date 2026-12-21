package wazzapi

import (
	"context"
	"net/http"
)

type DeviceItem struct {
	ID                    string  `json:"id"`
	Name                  string  `json:"name"`
	SessionName           string  `json:"session_name"`
	Status                string  `json:"status"`
	IsPrimary             bool    `json:"is_primary"`
	AutoWarmerEnabled     bool    `json:"auto_warmer_enabled"`
	TotalMessagesSent     int     `json:"total_messages_sent"`
	TotalMessagesReceived int     `json:"total_messages_received"`
	ContactsSyncedCount   int     `json:"contacts_synced_count"`
	CreatedAt             Time    `json:"created_at"`
	UpdatedAt             Time    `json:"updated_at"`
	PhoneNumber           *string `json:"phone_number,omitempty"`
	LastConnectedAt       *Time   `json:"last_connected_at,omitempty"`
	LastHealthCheckAt     *Time   `json:"last_health_check_at,omitempty"`
	LastContactSyncAt     *Time   `json:"last_contact_sync_at,omitempty"`
	LastContactSyncStatus *string `json:"last_contact_sync_status,omitempty"`
}

type DeviceListResponse struct {
	Devices []DeviceItem `json:"devices"`
	Total   int          `json:"total"`
	Limit   int          `json:"limit"`
	Offset  int          `json:"offset"`
}

type DeviceResponse struct {
	DeviceItem
	Timezone           string  `json:"timezone"`
	ConnectionAttempts int     `json:"connection_attempts"`
	DailyMessageLimit  int     `json:"daily_message_limit"`
	MessageDelayMs     int     `json:"message_delay_ms"`
	BackendID          *string `json:"backend_id,omitempty"`
}

type ListDevicesOptions struct {
	Limit     int    `url:"limit"`
	Offset    int    `url:"offset"`
	Status    string `url:"status"`
	Search    string `url:"search"`
	SortBy    string `url:"sort_by"`
	SortOrder string `url:"sort_order"`
}

// DevicesService manages WhatsApp devices (linked WhatsApp accounts).
type DevicesService struct{ client *Client }

func (s *DevicesService) List(ctx context.Context, opts *ListDevicesOptions) (*DeviceListResponse, error) {
	return send[DeviceListResponse](ctx, s.client, http.MethodGet, "/api/v1/devices", query(opts), nil)
}

func (s *DevicesService) Get(ctx context.Context, deviceID string) (*DeviceResponse, error) {
	return send[DeviceResponse](ctx, s.client, http.MethodGet, "/api/v1/devices/{device_id}", nil, nil, "device_id", deviceID)
}

// Link creates a device and starts linking a WhatsApp account.
func (s *DevicesService) Link(ctx context.Context, payload Object) (Object, error) {
	return sendObject(ctx, s.client, http.MethodPost, "/api/v1/devices", nil, payload)
}

func (s *DevicesService) GetQR(ctx context.Context, deviceID string) (Object, error) {
	return sendObject(ctx, s.client, http.MethodGet, "/api/v1/devices/{device_id}/qr", nil, nil, "device_id", deviceID)
}

// PairPhone requests a pairing code to link the device by phone number.
func (s *DevicesService) PairPhone(ctx context.Context, deviceID, phone string) (Object, error) {
	return sendObject(ctx, s.client, http.MethodPost, "/api/v1/devices/{device_id}/pair-phone", nil, Object{"phone": phone}, "device_id", deviceID)
}

func (s *DevicesService) GetStatus(ctx context.Context, deviceID string) (Object, error) {
	return sendObject(ctx, s.client, http.MethodGet, "/api/v1/devices/{device_id}/status", nil, nil, "device_id", deviceID)
}

func (s *DevicesService) Disconnect(ctx context.Context, deviceID string) (Object, error) {
	return sendObject(ctx, s.client, http.MethodPost, "/api/v1/devices/{device_id}/disconnect", nil, nil, "device_id", deviceID)
}

func (s *DevicesService) Reconnect(ctx context.Context, deviceID string) (Object, error) {
	return sendObject(ctx, s.client, http.MethodPost, "/api/v1/devices/{device_id}/reconnect", nil, nil, "device_id", deviceID)
}

func (s *DevicesService) GetProxy(ctx context.Context, deviceID string) (Object, error) {
	return sendObject(ctx, s.client, http.MethodGet, "/api/v1/devices/{device_id}/proxy", nil, nil, "device_id", deviceID)
}

func (s *DevicesService) UpdateProxy(ctx context.Context, deviceID string, payload Object) (Object, error) {
	return sendObject(ctx, s.client, http.MethodPatch, "/api/v1/devices/{device_id}/proxy", nil, payload, "device_id", deviceID)
}

func (s *DevicesService) TestProxy(ctx context.Context, payload Object) (Object, error) {
	return sendObject(ctx, s.client, http.MethodPost, "/api/v1/devices/proxy/test", nil, payload)
}
