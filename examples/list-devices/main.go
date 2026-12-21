// List WhatsApp devices. Set WAZZAPI_API_KEY.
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
	devices, err := client.Devices.List(context.Background(), &wazzapi.ListDevicesOptions{Limit: 20})
	if err != nil {
		log.Fatal(err)
	}
	for _, d := range devices.Devices {
		fmt.Printf("%s  %-12s %s\n", d.ID, d.Status, d.Name)
	}
}
