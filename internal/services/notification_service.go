package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	firebase "firebase.google.com/go"
	"firebase.google.com/go/messaging"
	"google.golang.org/api/option"
)

type NotificationService struct {
	client *messaging.Client
}

func NewNotificationService(serviceAccountPath string) (*NotificationService, error) {
	opt := option.WithCredentialsFile(serviceAccountPath)
	app, err := firebase.NewApp(context.Background(), nil, opt)
	if err != nil {
		return nil, fmt.Errorf("erreur initialisation Firebase App : %w", err)
	}

	client, err := app.Messaging(context.Background())
	if err != nil {
		return nil, fmt.Errorf("erreur initialisation client FCM : %w", err)
	}

	log.Println("Service de notification Firebase initialisé avec succès.")
	return &NotificationService{client: client}, nil
}

// Envoyer une notification push à un device spécifique via son token FCM
func (s *NotificationService) Send(ctx context.Context, token, title, body string, data any) error {

	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("erreur de sérialisation des données : %w", err)
	}

	var dataMap map[string]string
	if err := json.Unmarshal(jsonData, &dataMap); err != nil {
		return fmt.Errorf("erreur de conversion JSON → map : %w", err)
	}

	message := &messaging.Message{
		Token: token,
		Notification: &messaging.Notification{
			Title: title,
			Body:  body,
		},
		Data: dataMap,
	}

	if _, err := s.client.Send(ctx, message); err != nil {
		return fmt.Errorf("échec d’envoi de la notification : %w", err)
	}

	log.Printf("📩 Notification envoyée à %s | Titre: %s", token, title)
	return nil
}

// Envoyer une notification à plusieurs tokens
func (s *NotificationService) SendToMany(ctx context.Context, tokens []string, title, body string, data any) error {
	if len(tokens) == 0 {
		return fmt.Errorf("aucun token fourni")
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("erreur de sérialisation : %w", err)
	}

	var dataMap map[string]string
	if err := json.Unmarshal(jsonData, &dataMap); err != nil {
		return fmt.Errorf("erreur conversion JSON → map : %w", err)
	}

	message := &messaging.MulticastMessage{
		Tokens: tokens,
		Notification: &messaging.Notification{
			Title: title,
			Body:  body,
		},
		Data: dataMap,
	}

	br, err := s.client.SendMulticast(ctx, message)
	if err != nil {
		return fmt.Errorf("échec d’envoi multicast : %w", err)
	}

	log.Printf("📦 Notifications envoyées : %d réussies, %d échouées",
		br.SuccessCount, br.FailureCount)

	return nil
}
