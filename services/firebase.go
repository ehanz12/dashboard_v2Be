package services

import (
	"context"
	"log"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/messaging"
	"google.golang.org/api/option"
)

var FCMClient *messaging.Client

func InitFirebase() {
	opt := option.WithCredentialsFile("firebase-service-account.json")
	app, err := firebase.NewApp(context.Background(), nil, opt)
	if err != nil {
		log.Fatalf("error initializing Firebase: %v", err)
	}
	FCMClient, err = app.Messaging(context.Background())
	if err != nil {
		log.Fatalf("error initializing FCM client: %v", err)
	}
}

func SendPushNotification(
	token string,
	title string,
	body string,
) error {
	return SendPushNotificationWithData(token, title, body, nil, "")
}

// SendPushNotificationWithData sends an FCM notification with optional data
// payload and a specific Android notification channel.
func SendPushNotificationWithData(
	token string,
	title string,
	body string,
	data map[string]string,
	androidChannelID string,
) error {

	message := &messaging.Message{
		Token: token,
		Notification: &messaging.Notification{
			Title: title,
			Body:  body,
		},
		Data: data,
	}

	if androidChannelID != "" {
		message.Android = &messaging.AndroidConfig{
			Priority: "high",
			Notification: &messaging.AndroidNotification{
				ChannelID: androidChannelID,
				Icon:      "ic_notification",
				Sound:     "default",
			},
		}
	}

	_, err := FCMClient.Send(
		context.Background(),
		message,
	)

	return err
}
