package wazzapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// APIError is a non-success API response. Message is the most useful text
// from the body: a string `detail`, the first validation `msg`, or `message`.
// Details holds the decoded `detail` value, or the whole body.
type APIError struct {
	StatusCode int
	Status     string
	Message    string
	Details    any
	Body       []byte
}

func (e *APIError) Error() string {
	return fmt.Sprintf("wazzapi: API error %d: %s", e.StatusCode, e.Message)
}

// Code returns details.code when the API sends a machine-readable code,
// for example "cursor_expired" or "poller_conflict".
func (e *APIError) Code() string {
	if details, ok := e.Details.(map[string]any); ok {
		code, _ := details["code"].(string)
		return code
	}
	return ""
}

func newAPIError(statusCode int, status string, body []byte) *APIError {
	e := &APIError{StatusCode: statusCode, Status: status, Body: body, Message: strings.TrimSpace(strings.TrimPrefix(status, fmt.Sprint(statusCode)))}
	if e.Message == "" {
		e.Message = http.StatusText(statusCode)
	}
	var payload any
	if json.Unmarshal(body, &payload) != nil {
		if text := strings.TrimSpace(string(body)); text != "" {
			e.Details = text
		}
		return e
	}
	object, isObject := payload.(map[string]any)
	if !isObject {
		e.Details = payload
		e.Message = formatMessage(payload)
		return e
	}
	detail, hasDetail := object["detail"]
	e.Details = payload
	if hasDetail {
		e.Details = detail
	}
	switch d := e.Details.(type) {
	case string:
		e.Message = d
	case []any:
		if len(d) > 0 {
			if first, ok := d[0].(map[string]any); ok {
				if msg, ok := first["msg"].(string); ok {
					e.Message = msg
					break
				}
			}
			e.Message = formatMessage(d[0])
		}
	default:
		if message, ok := object["message"]; ok {
			e.Message = formatMessage(message)
		}
	}
	return e
}

func formatMessage(value any) string {
	if s, ok := value.(string); ok {
		return s
	}
	if value == nil {
		return "Request failed"
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return "Request failed"
	}
	return string(encoded)
}

// StatusCode returns the HTTP status of an *APIError in err, or 0.
func StatusCode(err error) int {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.StatusCode
	}
	return 0
}

// MediaError reports a media download, integrity, or decryption failure.
type MediaError struct{ Message string }

func (e *MediaError) Error() string { return "wazzapi: media: " + e.Message }
