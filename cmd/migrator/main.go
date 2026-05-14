package main

import (
	"filip-mail-migrator/internal/config"
	"filip-mail-migrator/internal/imapclient"
	"filip-mail-migrator/internal/models"
	"filip-mail-migrator/internal/worker"
	"fmt"
	"log"
)

func main() {
	log.Printf("Startujemy migrator poczty...")
	cfg, err := config.LoadConfig("./config.json")
	if err != nil {
		log.Fatalf("Błąd otwirania pliku config. Zakończenie programu. Error: %v\n", err)
	}

	fmt.Printf("%v\n", cfg)

	emailClient := imapclient.NewCurlIMAPClient(
		cfg.Source.Server,
		cfg.Source.Login,
		cfg.Source.Password,
		cfg.Source.Port,
	)

	ids, err := emailClient.FetchUIDs("INBOX")
	if err != nil {
		log.Fatalf("Błąd Fetchowania UIDs: %v", err)
	}
	log.Printf("Znaleziono %d maili. Rozpoczynam pobieranie...", len(ids))

	var emailsToProcess []models.Email

	for _, id := range ids {

		task := models.Email{
			UID:    uint32(id),
			Folder: "INBOX",
		}
		emailsToProcess = append(emailsToProcess, task)
	}

	log.Printf("Uruchamiam Pool...")
	if err := worker.StartProcessing(4, emailsToProcess, emailClient); err != nil {
		log.Fatalf("Błąd Worker Poola: %v", err)
	}

	log.Printf("Wszystkie zadania zakończone sukcesem!")
}
