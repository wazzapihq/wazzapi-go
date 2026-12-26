# WazzAPI Go SDK

The official Go SDK for [WazzAPI](https://wazzapi.com), the WhatsApp API for teams.

Use it to send WhatsApp messages, manage devices, conversations, contacts, groups, templates, and campaigns, verify webhooks, consume events over Pull long polling, and download encrypted WhatsApp media.

```go
client, _ := wazzapi.NewClient(wazzapi.WithAPIKey(os.Getenv("WAZZAPI_API_KEY")))

resp, err := client.Messages.Send(ctx, wazzapi.SendMessageRequest{
	PhoneNumber:       "6281234567890",
	WhatsAppAccountID: "your-whatsapp-account-id",
	Content:           wazzapi.Ptr("Hello from WazzAPI!"),
})
```

## Highlights

- Typed services and models for the main WazzAPI resources.
- `Client.Do` reaches every other public `/api/v1` endpoint.
- API keys and OAuth 2.1 access tokens, with a pluggable `TokenSource`.
- Webhook signature verification and typed webhook events.
- A Pull consumer with at-least-once delivery and a durable offset store.
- Encrypted WhatsApp media download with integrity checks.
- Only the Go standard library. No third-party dependencies.

## Requirements

- Go 1.24 or later.
- A WazzAPI account and an API key.

Need an account? Sign up at <https://app.wazzapi.com> with your Google organization account. WazzAPI creates a workspace for you on the first sign-in. Create an API key under **Developers → Credentials**.

> **Warning:** Do not embed your API key in a mobile app, a browser bundle, or any program that you give to end users. Keep the key on your server.

## Install

```bash
go get github.com/wazzapihq/wazzapi-go
```

```go
import "github.com/wazzapihq/wazzapi-go"
```

The package name is `wazzapi`.

## Configuration

For most integrations, you only need your API key in `WAZZAPI_API_KEY`. To receive webhooks, also set `WAZZAPI_WEBHOOK_SECRET`.

The SDK uses `https://api.wazzapi.com` by default. You do not need to set a base URL.

| Option | Purpose |
| --- | --- |
| `WithAPIKey(key)` | Authenticate with a WazzAPI API key. |
| `WithTokenSource(source)` | Authenticate with a token that changes, for example an OAuth access token. |
| `WithBaseURL(url)` | Use a different API host. |
| `WithTimeout(d)` | Set the per-request timeout. The default is 30 seconds. |
| `WithHTTPClient(c)` | Use your own `*http.Client`, for example for a proxy or tracing. |
| `WithHeader(k, v)` | Add a header to every request. |
| `WithUserAgent(ua)` | Set the `User-Agent` header. |

## Quick start

### Send a message

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/wazzapihq/wazzapi-go"
)

func main() {
	client, err := wazzapi.NewClient(wazzapi.WithAPIKey(os.Getenv("WAZZAPI_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}

	resp, err := client.Messages.Send(context.Background(), wazzapi.SendMessageRequest{
		PhoneNumber:       "6281234567890",
		WhatsAppAccountID: "your-whatsapp-account-id",
		Content:           wazzapi.Ptr("Hi {{firstName}}, your order is ready."),
		CustomVariables:   wazzapi.Object{"firstName": "Rani"},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(resp.MessageID, resp.Status)
}
```

Optional fields are pointers. Use `wazzapi.Ptr(value)` to set them, for example `ValidatePhone: wazzapi.Ptr(false)`.

### List devices

A device is a linked WhatsApp account. Use its ID as `WhatsAppAccountID` when you send messages.

```go
devices, err := client.Devices.List(ctx, &wazzapi.ListDevicesOptions{Status: "connected"})
for _, d := range devices.Devices {
	fmt.Println(d.ID, d.Name, d.Status)
}
```

### Send media

```go
client.Messages.SendImage(ctx, wazzapi.SendMessageRequest{
	PhoneNumber:       "6281234567890",
	WhatsAppAccountID: accountID,
	MediaURL:          wazzapi.Ptr("https://example.com/menu.jpg"),
	Caption:           wazzapi.Ptr("Our new menu"),
})
```

`SendVideo`, `SendVoice`, `SendDocument`, `SendLocation`, and `SendContact` take the same `SendMessageRequest`. `SendButtons` and `SendList` take `ButtonReplyRequest` and `ListReplyRequest`.

## Services

| Service | Covers |
| --- | --- |
| `client.Messages` | Send text, media, location, contact cards, buttons, and lists. Read, look up, retry, and cancel messages. Message statistics. |
| `client.Devices` | List and inspect devices, link a device, QR and phone pairing, status, disconnect, reconnect, proxy settings. |
| `client.Conversations` | Shared inbox conversations, message history and search, reply, update, clear, delete. |
| `client.Contacts` | Contact CRUD, contact groups and members, CSV import and export, sync from WhatsApp, profile pictures. |
| `client.Groups` | WhatsApp groups: list, create, participants, send messages, name, topic, photo, settings, invite links, join, leave. |
| `client.Templates` | Message template CRUD, preview, and built-in variables. |
| `client.Campaigns` | Campaign CRUD, execute, pause, resume, cancel. |
| `client.WebhookSubscriptions` | Webhook subscription CRUD, delivery events, ping. |
| `client.PullSubscriptions` | Pull subscription CRUD, token rotation, poll, skip. |

### Other endpoints

Use `Client.Do` for a public endpoint that has no typed method. The client adds your credential and returns the raw response:

```go
resp, err := client.Do(ctx, &wazzapi.Request{
	Method: http.MethodGet,
	Path:   "/api/v1/labels",
})
var labels wazzapi.Object
json.Unmarshal(resp.Body, &labels)
```

Escape caller input in a path with `wazzapi.PathSegment`. It rejects values such as `..` that would change the path.

## Authentication

The SDK sends the credential as `Authorization: Bearer <token>`. It accepts a WazzAPI API key or an OAuth 2.1 access token for your workspace.

For an API key, use `WithAPIKey`. For a token that expires, implement `TokenSource`. The client calls it before each request:

```go
type myTokens struct{ /* your OAuth token store */ }

func (t *myTokens) Token(ctx context.Context) (string, error) {
	return t.freshAccessToken(ctx) // refresh before expiry
}

client, _ := wazzapi.NewClient(wazzapi.WithTokenSource(&myTokens{}))
```

## Error handling

A non-success response returns `*wazzapi.APIError`:

```go
_, err := client.Messages.Get(ctx, "missing-message-id")

var apiErr *wazzapi.APIError
if errors.As(err, &apiErr) {
	fmt.Println(apiErr.StatusCode) // 404
	fmt.Println(apiErr.Message)    // the API error text
	fmt.Println(apiErr.Details)    // decoded detail, for example validation errors
}
```

`wazzapi.StatusCode(err)` returns the HTTP status, or 0 when the error is not an API error. A status of 409 usually means that the WhatsApp device is not connected.

## Webhooks

Verify the signature on the raw request body before you parse it. `VerifyAndParse` checks the `X-Wazzapi-Signature`, `X-Wazzapi-Event`, and `X-Wazzapi-Event-ID` headers:

```go
handler := wazzapi.WebhookHandler{Secret: os.Getenv("WAZZAPI_WEBHOOK_SECRET")}

http.HandleFunc("POST /webhooks", func(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	event, err := handler.VerifyAndParse(body, r.Header)
	if err != nil {
		http.Error(w, "invalid webhook", http.StatusUnauthorized)
		return
	}
	if event.Message != nil {
		log.Println(event.EventType, event.Message.PhoneNumber)
	}
	w.WriteHeader(http.StatusNoContent)
})
```

| Event family | Event types | Field |
| --- | --- | --- |
| Message | `message.received`, `message.sent`, `message.delivered`, `message.read`, `message.failed` | `event.Message` |
| Reaction | `message.reaction` | `event.Reaction` |
| Device | `device.connected`, `device.disconnected` | `event.Device` |

## Pull events

Pull delivery lets you read events without a public webhook URL. Create a subscription, then run a consumer:

```go
sub, _ := client.PullSubscriptions.Create(ctx, wazzapi.PullSubscriptionCreateRequest{
	SubscribedEvents: []string{"message.received"},
})
token := *sub.Token // the API shows the token only once; store it

consumer := &wazzapi.PullConsumer{
	Client:         client,
	SubscriptionID: sub.ID,
	Token:          token,
	Offsets:        myOffsetStore, // implements Load and Save
	OnEvent: func(ctx context.Context, e wazzapi.PullEventEnvelope) error {
		return handle(e)
	},
}
err := consumer.Run(ctx)
```

The consumer saves the next offset only after `OnEvent` succeeds for the whole batch, so a failed batch is delivered again. Make your handler idempotent: use `event.EventID` to drop duplicates. `Run` retries a poller conflict and rate limits. It stops with `wazzapi.ErrCursorExpired` when the stored offset is older than the retained events.

## Media downloads

Incoming media arrives encrypted from the WhatsApp CDN. `DownloadMedia` downloads, verifies, and decrypts it:

```go
file, err := wazzapi.DownloadMedia(ctx, mediaURL, mediaKey, "application/pdf", &wazzapi.DownloadMediaOptions{
	FileSHA256:    fileSHA256,    // optional plaintext hash
	FileEncSHA256: fileEncSHA256, // optional encrypted hash
	FileName:      "invoice.pdf",
})
os.WriteFile(file.FileName, file.Content, 0o600)
```

## Examples

Run the examples from this repository:

```bash
WAZZAPI_API_KEY=... go run ./examples/list-devices
WAZZAPI_API_KEY=... WAZZAPI_WHATSAPP_ACCOUNT_ID=... WAZZAPI_TO=6281234567890 go run ./examples/send-message
WAZZAPI_WEBHOOK_SECRET=... go run ./examples/verify-webhook
WAZZAPI_API_KEY=... WAZZAPI_PULL_SUBSCRIPTION_ID=... WAZZAPI_PULL_TOKEN=... go run ./examples/pull-events
```

## Command line

The [WazzAPI CLI](https://github.com/wazzapihq/wazzapi-cli) is built on this SDK. Use it to call any public endpoint from a terminal.

## Other SDKs

- Python: <https://github.com/wazzapihq/wazzapi-py>
- Node.js and TypeScript: <https://github.com/wazzapihq/wazzapi-node>

## Development

```bash
go vet ./...
go test ./...
```

## License

MIT. See [LICENSE](LICENSE).
