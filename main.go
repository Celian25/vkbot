package main

import (
	"context"
	"fmt"
	"github.com/SevereCloud/vksdk/v3/api"
	"github.com/SevereCloud/vksdk/v3/callback"
	"github.com/SevereCloud/vksdk/v3/events"
	"github.com/joho/godotenv"
	"github.com/revrost/go-openrouter"
	"log"
	"net/http"
	"os"
	"strconv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	cb := callback.NewCallback()
	vk := api.NewVK(os.Getenv("VK_TOKEN"))

	orClient := openrouter.NewClient(
		os.Getenv("OPEN_ROUTER_KEY"),
		openrouter.WithXTitle("My bot"),
	)

	groupID, err := strconv.Atoi(os.Getenv("GROUP_ID"))
	if err != nil {
		log.Fatalf("Error parsing group id: %v", err)
	}

	cb.ConfirmationKeys[groupID] = os.Getenv("CONFIRM_KEY")

	cb.MessageNew(func(ctx context.Context, obj events.MessageNewObject) {
		log.Print(obj.Message.Text)
		_, err := vk.MessagesSend(api.Params{
			"peer_id":   obj.Message.PeerID,
			"message":   "Ваше сообщение обрабатывается, пожалуйста подождите...",
			"reply_to":  obj.Message.ID,
			"random_id": 0,
		})
		if err != nil {
			log.Print(err)
			return
		}

		go func() {
			err := handleMessageToAI(obj, orClient, vk)
			if err != nil {
				log.Print(err)
				return
			}
		}()
	})

	http.HandleFunc("/callback", cb.HandleFunc)

	if err := http.ListenAndServe(":8000", nil); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func handleMessageToAI(obj events.MessageNewObject, client *openrouter.Client, vk *api.VK) error {
	resp, err := client.CreateChatCompletion(context.Background(), openrouter.ChatCompletionRequest{
		Model: "deepseek/deepseek-chat-v3.1:free",
		Messages: []openrouter.ChatCompletionMessage{
			openrouter.SystemMessage("Отвечай только чистым текстом, без Markdown, без HTML, без форматирования."),
			openrouter.UserMessage(obj.Message.Text),
		},
	})
	if err != nil {
		return fmt.Errorf("error sending message to AI: %v", err)
	}

	text := resp.Choices[0].Message.Content.Text
	if len(text) > 4096 {
		text = text[:4096]
	}

	_, err = vk.MessagesSend(api.Params{
		"peer_id":   obj.Message.PeerID,
		"message":   text,
		"reply_to":  obj.Message.ID,
		"random_id": 0,
	})
	if err != nil {
		return fmt.Errorf("error sending message to customer: %v", err)
	}

	return nil
}
