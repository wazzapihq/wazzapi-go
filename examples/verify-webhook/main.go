// Receive WazzAPI webhooks on :8080/webhooks. Set WAZZAPI_WEBHOOK_SECRET.
package main

import (
	"io"
	"log"
	"net/http"
	"os"

	"github.com/wazzapihq/wazzapi-go-sdk"
)

func main() {
	handler := wazzapi.WebhookHandler{Secret: os.Getenv("WAZZAPI_WEBHOOK_SECRET")}
	http.HandleFunc("POST /webhooks", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			http.Error(w, "read error", http.StatusBadRequest)
			return
		}
		event, err := handler.VerifyAndParse(body, r.Header)
		if err != nil {
			http.Error(w, "invalid webhook", http.StatusUnauthorized)
			return
		}
		switch {
		case event.Message != nil:
			log.Printf("%s from %s", event.EventType, event.Message.PhoneNumber)
		case event.Device != nil:
			log.Printf("%s for account %s", event.EventType, event.Device.WhatsAppAccountID)
		}
		w.WriteHeader(http.StatusNoContent)
	})
	log.Fatal(http.ListenAndServe(":8080", nil))
}
