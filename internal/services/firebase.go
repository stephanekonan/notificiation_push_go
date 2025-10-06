package services

import (
	"context"
	"log"
	"os"

	"cloud.google.com/go/firestore"
	firebase "firebase.google.com/go"
	"google.golang.org/api/option"
)

var firestoreClient *firestore.Client

func InitFirestore() {
	serviceAccountKeyPath := "utils/configs/serviceAccountKey.json"
	projectID := os.Getenv("FIREBASE_PROJECT_ID")

	if projectID == "" {
		log.Fatalf("❌ La variable d'environnement FIREBASE_PROJECT_ID n'est pas définie.")
	}

	opt := option.WithCredentialsFile(serviceAccountKeyPath)
	conf := &firebase.Config{ProjectID: projectID}

	app, err := firebase.NewApp(context.Background(), conf, opt)
	if err != nil {
		log.Fatalf("❌ Erreur lors de l’initialisation de Firebase App : %v", err)
	}

	firestoreClient, err = app.Firestore(context.Background())
	if err != nil {
		log.Fatalf("❌ Erreur lors de l’initialisation de Firestore : %v", err)
	}

	log.Println("✅ Firestore initialisé avec succès.")
}

func GetFirestoreClient() *firestore.Client {
	if firestoreClient == nil {
		log.Fatalf("⚠️ Le client Firestore n’a pas été initialisé. Appelle InitFirestore() avant toute utilisation.")
	}
	return firestoreClient
}

func CloseFirestore() {
	if firestoreClient != nil {
		_ = firestoreClient.Close()
		log.Println("🧹 Connexion à Firestore fermée avec succès.")
	}
}
