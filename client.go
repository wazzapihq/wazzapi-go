// Package wazzapi is the official Go SDK for the WazzAPI public API.
//
// The client mirrors the Python and Node SDKs: typed services for devices,
// messages, conversations, contacts, groups, templates, campaigns, webhook
// subscriptions, and Pull subscriptions, plus webhook verification, a Pull
// consumer, and encrypted media download. Client.Do reaches every other
// public /api/v1 operation.
//
// The client sends a credential as Authorization: Bearer and never verifies
// it. The credential is a WazzAPI API key or an OAuth 2.1 access token from
// a TokenSource. The engine verifies both.
package wazzapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	Version        = "0.1.0"
	DefaultBaseURL = "https://api.wazzapi.com"
	DefaultTimeout = 30 * time.Second
)

// TokenSource returns the bearer token for each request. Use it for OAuth
// access tokens that expire and refresh.
type TokenSource interface {
	Token(ctx context.Context) (string, error)
}

// StaticToken is a TokenSource for a fixed API key or access token.
type StaticToken string

func (t StaticToken) Token(context.Context) (string, error) { return string(t), nil }

type Client struct {
	baseURL    string
	httpClient *http.Client
	tokens     TokenSource
	headers    http.Header
	timeout    time.Duration
	userAgent  string

	Campaigns            *CampaignsService
	Contacts             *ContactsService
	Conversations        *ConversationsService
	Devices              *DevicesService
	Groups               *GroupsService
	Messages             *MessagesService
	Templates            *TemplatesService
	WebhookSubscriptions *WebhookSubscriptionsService
	PullSubscriptions    *PullSubscriptionsService
}

type Option func(*Client)

// WithAPIKey authenticates with a WazzAPI API key. A "Bearer " prefix is
// accepted and removed.
func WithAPIKey(key string) Option {
	return func(c *Client) { c.tokens = StaticToken(trimBearer(key)) }
}

// WithTokenSource authenticates with a dynamic token, for example an OAuth
// access token that refreshes.
func WithTokenSource(source TokenSource) Option {
	return func(c *Client) { c.tokens = source }
}

func WithBaseURL(baseURL string) Option {
	return func(c *Client) { c.baseURL = baseURL }
}

// WithHTTPClient sets the HTTP client, for example to add a proxy, tracing,
// or a test transport.
func WithHTTPClient(client *http.Client) Option {
	return func(c *Client) { c.httpClient = client }
}

// WithTimeout sets the default per-request timeout. Pull polls extend it by
// their long-poll wait.
func WithTimeout(timeout time.Duration) Option {
	return func(c *Client) { c.timeout = timeout }
}

// WithHeader adds a header to every request.
func WithHeader(key, value string) Option {
	return func(c *Client) { c.headers.Set(key, value) }
}

func WithUserAgent(userAgent string) Option {
	return func(c *Client) { c.userAgent = userAgent }
}

func NewClient(opts ...Option) (*Client, error) {
	c := &Client{
		baseURL:    DefaultBaseURL,
		httpClient: http.DefaultClient,
		headers:    http.Header{},
		timeout:    DefaultTimeout,
		userAgent:  "wazzapi-go/" + Version,
	}
	for _, opt := range opts {
		opt(c)
	}
	parsed, err := url.Parse(strings.TrimRight(strings.TrimSpace(c.baseURL), "/"))
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil, fmt.Errorf("wazzapi: base URL must be an absolute http(s) URL, got %q", c.baseURL)
	}
	parsed.RawQuery, parsed.Fragment = "", ""
	c.baseURL = parsed.String()

	c.Campaigns = &CampaignsService{c}
	c.Contacts = &ContactsService{c}
	c.Conversations = &ConversationsService{c}
	c.Devices = &DevicesService{c}
	c.Groups = &GroupsService{c}
	c.Messages = &MessagesService{c}
	c.Templates = &TemplatesService{c}
	c.WebhookSubscriptions = &WebhookSubscriptionsService{c}
	c.PullSubscriptions = &PullSubscriptionsService{c}
	return c, nil
}

func (c *Client) BaseURL() string { return c.baseURL }

// URL joins the base URL, an escaped path, and a query.
func (c *Client) URL(path string, query url.Values) string {
	endpoint := c.baseURL + path
	if encoded := query.Encode(); encoded != "" {
		endpoint += "?" + encoded
	}
	return endpoint
}

// Request is a raw API request for Client.Do. Path must start with "/" and
// carry escaped segments; use PathSegment for caller input.
type Request struct {
	Method      string
	Path        string
	Query       url.Values
	Header      http.Header
	Body        []byte
	ContentType string
	// Timeout overrides the client timeout for this request.
	Timeout time.Duration
}

type Response struct {
	StatusCode int
	Header     http.Header
	Body       []byte
}

// ContentType returns the response Content-Type header.
func (r *Response) ContentType() string { return r.Header.Get("Content-Type") }

// Do sends a raw request. It returns *APIError for a status of 400 or more.
// An Authorization header on the request replaces the client credential.
func (c *Client) Do(ctx context.Context, r *Request) (*Response, error) {
	if !strings.HasPrefix(r.Path, "/") {
		return nil, fmt.Errorf("wazzapi: request path must start with /: %q", r.Path)
	}
	timeout := r.Timeout
	if timeout == 0 {
		timeout = c.timeout
	}
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}

	var body io.Reader
	if r.Body != nil {
		body = bytes.NewReader(r.Body)
	}
	req, err := http.NewRequestWithContext(ctx, r.Method, c.URL(r.Path, r.Query), body)
	if err != nil {
		return nil, fmt.Errorf("wazzapi: build request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)
	for k, values := range c.headers {
		req.Header[k] = append([]string(nil), values...)
	}
	for k, values := range r.Header {
		req.Header[k] = append([]string(nil), values...)
	}
	if r.ContentType != "" {
		req.Header.Set("Content-Type", r.ContentType)
	}
	if req.Header.Get("Authorization") == "" && c.tokens != nil {
		token, err := c.tokens.Token(ctx)
		if err != nil {
			return nil, fmt.Errorf("wazzapi: get token: %w", err)
		}
		if token = trimBearer(token); token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("wazzapi: %s %s: %w", r.Method, r.Path, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("wazzapi: read response: %w", err)
	}
	if resp.StatusCode >= 400 {
		return nil, newAPIError(resp.StatusCode, resp.Status, raw)
	}
	return &Response{StatusCode: resp.StatusCode, Header: resp.Header, Body: raw}, nil
}

// call sends a JSON request and decodes a JSON response into out.
func (c *Client) call(ctx context.Context, method, path string, query url.Values, in, out any) error {
	req := &Request{Method: method, Path: path, Query: query}
	if in != nil {
		encoded, err := json.Marshal(in)
		if err != nil {
			return fmt.Errorf("wazzapi: encode request: %w", err)
		}
		req.Body, req.ContentType = encoded, "application/json"
	}
	resp, err := c.Do(ctx, req)
	if err != nil {
		return err
	}
	return decode(resp.Body, out)
}

func decode(body []byte, out any) error {
	if out == nil || len(bytes.TrimSpace(body)) == 0 {
		return nil
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("wazzapi: decode response: %w", err)
	}
	return nil
}

func trimBearer(token string) string {
	token = strings.TrimSpace(token)
	if len(token) > 7 && strings.EqualFold(token[:7], "bearer ") {
		return strings.TrimSpace(token[7:])
	}
	return token
}

// send fills a path template with name/value pairs, sends the request, and
// decodes the JSON response into a new T. Services use it for every call.
func send[T any](ctx context.Context, c *Client, method, template string, q url.Values, in any, params ...string) (*T, error) {
	p, err := path(template, params...)
	if err != nil {
		return nil, err
	}
	out := new(T)
	if err := c.call(ctx, method, p, q, in, out); err != nil {
		return nil, err
	}
	return out, nil
}

// sendObject is send for open JSON object responses.
func sendObject(ctx context.Context, c *Client, method, template string, q url.Values, in any, params ...string) (Object, error) {
	out, err := send[Object](ctx, c, method, template, q, in, params...)
	if err != nil {
		return nil, err
	}
	return *out, nil
}
