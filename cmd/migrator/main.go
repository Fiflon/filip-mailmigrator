package main

import (
	"filip-mail-migrator/internal/config"
	"filip-mail-migrator/internal/imapclient"
	"filip-mail-migrator/internal/logger"
	"filip-mail-migrator/internal/models"
	"filip-mail-migrator/internal/worker"
	"fmt"
)

func main() {
	logger.Info("Startujemy migrator poczty...")
	cfg, err := config.LoadConfig("./config.json")
	if err != nil {
		logger.Fatal("Błąd otwirania pliku config. Zakończenie programu. Error: %v", err)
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
		logger.Fatal("Błąd Fetchowania UIDs: %v", err)
	}
	logger.Info("Znaleziono %d maili. Rozpoczynam pobieranie...", len(ids))

	var emailsToProcess []models.Email

	for _, id := range ids {
		task := models.Email{
			UID:    uint32(id),
			Folder: "INBOX",
		}
		emailsToProcess = append(emailsToProcess, task)
	}

	logger.Info("Uruchamiam Pool...")
	if err := worker.StartProcessing(4, emailsToProcess, emailClient); err != nil {
		logger.Fatal("Błąd Worker Poola: %v", err)
	}

	logger.Success("Wszystkie zadania zakończone sukcesem!")
}
