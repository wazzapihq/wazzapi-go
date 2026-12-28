package wazzapi_test

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/wazzapihq/wazzapi-go"
)

type captured struct {
	method, path, query, auth, poller string
	body                              map[string]any
}

func server(t *testing.T, status int, response string, got *[]captured) *wazzapi.Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		c := captured{method: r.Method, path: r.URL.EscapedPath(), query: r.URL.RawQuery, auth: r.Header.Get("Authorization"), poller: r.Header.Get("X-Wazzapi-Poller-ID")}
		_ = json.Unmarshal(raw, &c.body)
		*got = append(*got, c)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(response))
	}))
	t.Cleanup(srv.Close)
	client, err := wazzapi.NewClient(wazzapi.WithBaseURL(srv.URL), wazzapi.WithAPIKey("Bearer key-1"))
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestSendMessageSendsTypedBodyWithBearerKey(t *testing.T) {
	var got []captured
	client := server(t, 200, `{"success":true,"message_id":"m1","status":"queued"}`, &got)

	resp, err := client.Messages.Send(context.Background(), wazzapi.SendMessageRequest{
		PhoneNumber:       "6281234567890",
		WhatsAppAccountID: "acc-1",
		Content:           wazzapi.Ptr("hi"),
		ValidatePhone:     wazzapi.Ptr(false),
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.MessageID != "m1" || resp.Status != "queued" {
		t.Fatalf("response %+v", resp)
	}
	c := got[0]
	if c.method != "POST" || c.path != "/api/v1/messages/send" || c.auth != "Bearer key-1" {
		t.Fatalf("request %+v", c)
	}
	want := map[string]any{"phone_number": "6281234567890", "whatsapp_account_id": "acc-1", "content": "hi", "validate_phone": false}
	if a, b := mustJSON(c.body), mustJSON(want); a != b {
		t.Fatalf("body %s, want %s", a, b)
	}
}

func TestPathParametersCannotEscapeTheResource(t *testing.T) {
	var got []captured
	client := server(t, 200, `{}`, &got)
	for _, id := range []string{"../admin", "a/b", "", ".."} {
		if _, err := client.Devices.Get(context.Background(), id); err == nil {
			t.Errorf("device id %q was accepted", id)
		}
	}
	if len(got) != 0 {
		t.Fatalf("sent %d requests", len(got))
	}
}

func TestAPIErrorCarriesStatusMessageAndDetails(t *testing.T) {
	var got []captured
	client := server(t, 422, `{"detail":[{"loc":["body","phone_number"],"msg":"field required"}]}`, &got)

	_, err := client.Devices.List(context.Background(), &wazzapi.ListDevicesOptions{Limit: 5, Status: "connected"})
	var apiErr *wazzapi.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 422 || apiErr.Message != "field required" {
		t.Fatalf("error %#v", err)
	}
	if got[0].query != "limit=5&status=connected" {
		t.Fatalf("query %q", got[0].query)
	}
}

type rotating struct{ calls int }

func (r *rotating) Token(context.Context) (string, error) {
	r.calls++
	return "oauth-" + string(rune('0'+r.calls)), nil
}

// Pull polls authenticate with the subscription token, never with the
// client credential.
func TestTokenSourceAndPullTokenOverride(t *testing.T) {
	var got []captured
	client := server(t, 200, `{"events":[],"next_offset":7,"has_more":false}`, &got)
	tokens := &rotating{}
	oauthClient, _ := wazzapi.NewClient(wazzapi.WithBaseURL(client.BaseURL()), wazzapi.WithTokenSource(tokens))

	if _, err := oauthClient.Devices.List(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if _, err := oauthClient.PullSubscriptions.Poll(context.Background(), "sub-1", "pull-token", wazzapi.PollOptions{PollerID: "p1"}); err != nil {
		t.Fatal(err)
	}
	if got[0].auth != "Bearer oauth-1" {
		t.Fatalf("token source auth %q", got[0].auth)
	}
	if got[1].auth != "Bearer pull-token" || got[1].poller != "p1" || tokens.calls != 1 {
		t.Fatalf("poll auth %q poller %q token calls %d", got[1].auth, got[1].poller, tokens.calls)
	}
}

type memoryOffsets struct{ saved []int64 }

func (m *memoryOffsets) Load(context.Context) (*int64, error) { return nil, nil }
func (m *memoryOffsets) Save(_ context.Context, offset int64) error {
	m.saved = append(m.saved, offset)
	return nil
}

// The offset advances only after every event in the batch succeeds, so a
// failed handler gets the events again (at-least-once delivery).
func TestPullConsumerSavesOffsetOnlyAfterHandlerSucceeds(t *testing.T) {
	var got []captured
	client := server(t, 200, `{"events":[{"id":"e1","sequence":5,"event_type":"message.received","timestamp":"2026-04-26T09:15:30","data":{}}],"next_offset":6,"has_more":false}`, &got)
	offsets := &memoryOffsets{}
	failing := &wazzapi.PullConsumer{Client: client, SubscriptionID: "sub", Token: "t", Offsets: offsets,
		OnEvent: func(context.Context, wazzapi.PullEventEnvelope) error { return errors.New("boom") }}
	if _, err := failing.ConsumeOnce(context.Background()); err == nil || len(offsets.saved) != 0 {
		t.Fatalf("err %v saved %v", err, offsets.saved)
	}
	var seen []int64
	ok := &wazzapi.PullConsumer{Client: client, SubscriptionID: "sub", Token: "t", Offsets: offsets,
		OnEvent: func(_ context.Context, e wazzapi.PullEventEnvelope) error {
			seen = append(seen, e.Sequence)
			return nil
		}}
	next, err := ok.ConsumeOnce(context.Background())
	if err != nil || next != 6 || len(seen) != 1 || offsets.saved[0] != 6 {
		t.Fatalf("next %d err %v seen %v saved %v", next, err, seen, offsets.saved)
	}
}

func TestPullConsumerReportsCursorExpired(t *testing.T) {
	var got []captured
	client := server(t, 410, `{"detail":{"code":"cursor_expired","message":"offset too old"}}`, &got)
	consumer := &wazzapi.PullConsumer{Client: client, SubscriptionID: "sub", Token: "t", Offsets: &memoryOffsets{},
		OnEvent: func(context.Context, wazzapi.PullEventEnvelope) error { return nil }}
	if _, err := consumer.ConsumeOnce(context.Background()); !errors.Is(err, wazzapi.ErrCursorExpired) {
		t.Fatalf("error %v", err)
	}
}

func TestWebhookVerifyAndParse(t *testing.T) {
	body := []byte(`{"id":"w1","event_type":"message.received","timestamp":"2026-04-26T09:15:30Z","organization_id":"o","webhook_id":"h","data":{"message_id":"m1","phone_number":"628","status":"delivered","direction":"inbound","message_type":"text","content":"Halo","whatsapp_account_id":"a"}}`)
	header := http.Header{}
	header.Set(wazzapi.SignatureHeader, wazzapi.GenerateWebhookSignature(body, "secret"))
	header.Set(wazzapi.EventHeader, "message.received")
	header.Set(wazzapi.EventIDHeader, "w1")

	event, err := wazzapi.ParseWebhook(body, header, "secret")
	if err != nil || event.Message == nil || *event.Message.Content != "Halo" || event.Device != nil {
		t.Fatalf("event %+v err %v", event, err)
	}

	tampered := bytes.Replace(body, []byte("Halo"), []byte("Hack"), 1)
	if _, err := wazzapi.ParseWebhook(tampered, header, "secret"); !errors.Is(err, wazzapi.ErrWebhookVerification) {
		t.Fatalf("tampered body: %v", err)
	}
	header.Set(wazzapi.EventHeader, "device.connected")
	if _, err := wazzapi.ParseWebhook(body, header, "secret"); !errors.Is(err, wazzapi.ErrWebhookVerification) {
		t.Fatalf("mismatched event header: %v", err)
	}

	reactionBody := []byte(`{"id":"w2","event_type":"message.reaction","timestamp":"2026-12-26T11:59:00Z","organization_id":"o","webhook_id":"h","data":{"device_id":"a","whatsapp_account_id":"a","sender":"6281234567890","target_whatsapp_message_id":"3EB0A1","emoji":"👍","action":"added","timestamp":"2026-12-26T11:59:00Z"}}`)
	reactionHeader := http.Header{}
	reactionHeader.Set(wazzapi.SignatureHeader, wazzapi.GenerateWebhookSignature(reactionBody, "secret"))
	reactionHeader.Set(wazzapi.EventHeader, "message.reaction")
	reactionHeader.Set(wazzapi.EventIDHeader, "w2")
	reactionEvent, err := wazzapi.ParseWebhook(reactionBody, reactionHeader, "secret")
	if err != nil || reactionEvent.Reaction == nil || reactionEvent.Message != nil || reactionEvent.Device != nil {
		t.Fatalf("reaction event %+v err %v", reactionEvent, err)
	}
	if reactionEvent.Reaction.Sender != "6281234567890" || reactionEvent.Reaction.Emoji != "👍" || reactionEvent.Reaction.Action != "added" {
		t.Fatalf("unexpected reaction data: %+v", reactionEvent.Reaction)
	}
}

func TestDownloadMediaDecryptsAndVerifiesHashes(t *testing.T) {
	plain := []byte("invoice contents")
	mediaKey := bytes.Repeat([]byte{7}, 32)
	encrypted := encryptMedia(t, mediaKey, plain)
	cdn := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(encrypted) }))
	defer cdn.Close()
	plainSum, encSum := sha256.Sum256(plain), sha256.Sum256(encrypted)

	result, err := wazzapi.DownloadMedia(context.Background(), cdn.URL, base64.StdEncoding.EncodeToString(mediaKey), "application/pdf", &wazzapi.DownloadMediaOptions{
		FileSHA256:    base64.StdEncoding.EncodeToString(plainSum[:]),
		FileEncSHA256: base64.StdEncoding.EncodeToString(encSum[:]),
		FileName:      "invoice.pdf",
	})
	if err != nil || !bytes.Equal(result.Content, plain) || result.FileName != "invoice.pdf" {
		t.Fatalf("result %+v err %v", result, err)
	}
	if _, err := wazzapi.DownloadMedia(context.Background(), cdn.URL, base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{8}, 32)), "application/pdf", nil); err == nil {
		t.Fatal("wrong media key was accepted")
	}
}

func TestTimeAcceptsTimestampsWithoutZone(t *testing.T) {
	var v struct{ At wazzapi.Time }
	if err := json.Unmarshal([]byte(`{"At":"2026-04-26T10:19:58.123456"}`), &v); err != nil {
		t.Fatal(err)
	}
	if !v.At.Equal(time.Date(2026, 4, 26, 10, 19, 58, 123456000, time.UTC)) {
		t.Fatalf("parsed %v", v.At)
	}
}

func encryptMedia(t *testing.T, mediaKey, plain []byte) []byte {
	t.Helper()
	expanded, err := hkdf.Key(sha256.New, mediaKey, nil, "WhatsApp Document Keys", 112)
	if err != nil {
		t.Fatal(err)
	}
	iv, aesKey, macKey := expanded[:16], expanded[16:48], expanded[48:80]
	pad := aes.BlockSize - len(plain)%aes.BlockSize
	padded := append(append([]byte(nil), plain...), bytes.Repeat([]byte{byte(pad)}, pad)...)
	block, _ := aes.NewCipher(aesKey)
	ciphertext := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(ciphertext, padded)
	mac := hmac.New(sha256.New, macKey)
	mac.Write(iv)
	mac.Write(ciphertext)
	return append(ciphertext, mac.Sum(nil)[:10]...)
}

func mustJSON(v any) string {
	raw, _ := json.Marshal(v)
	return string(raw)
}
