// Send a text message. Set WAZZAPI_API_KEY, WAZZAPI_WHATSAPP_ACCOUNT_ID,
// and WAZZAPI_TO (recipient phone number in international format).
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/wazzapihq/wazzapi-go-sdk"
)

func main() {
	client, err := wazzapi.NewClient(wazzapi.WithAPIKey(os.Getenv("WAZZAPI_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	resp, err := client.Messages.Send(context.Background(), wazzapi.SendMessageRequest{
		PhoneNumber:       os.Getenv("WAZZAPI_TO"),
		WhatsAppAccountID: os.Getenv("WAZZAPI_WHATSAPP_ACCOUNT_ID"),
		Content:           wazzapi.Ptr("Hello from WazzAPI!"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(resp.MessageID, resp.Status)
}
