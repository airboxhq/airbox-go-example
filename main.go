package main

import (
	"context"
	"fmt"
	"os"

	"github.com/airboxhq/airbox-go"
)

func main() {
	client := airbox.NewClient(os.Getenv("WHATSAPP_API_KEY"))

	data, err := client.Messages.Send(context.Background(), &airbox.SendMessageParams{
		To:      "+77011234567",
		Channel: "whatsapp",
		Type:    "text",
		Text:    &airbox.Text{
			Body: "Hello! Your order #1042 is ready, and you can pick it up today until 8 pm.",
		},
	}, airbox.WithIdempotencyKey("order-1042"))
	if err != nil {
		panic(err)
	}

	fmt.Println(data)
}
