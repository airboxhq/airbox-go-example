package main

import (
	"context"
	"fmt"
	"os"

	"github.com/airboxhq/airbox-go"
)

func main() {
	client := airbox.NewClient(os.Getenv("AIRBOX_API_KEY"))

	data, err := client.Messages.SendText(context.Background(), airbox.SendTextParams{
		To:      "+77011234567",
		Body:    "Hello! Your order #1042 is ready, and you can pick it up today until 8 pm.",
		Channel: "whatsapp",
	}, airbox.WithIdempotencyKey("order-1042"))
	if err != nil {
		panic(err)
	}

	fmt.Println(data)
}
