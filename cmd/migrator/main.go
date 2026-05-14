package main

import (
	"filip-mail-migrator/internal/config"
	"filip-mail-migrator/internal/imapclient"
	"filip-mail-migrator/internal/models"
	"filip-mail-migrator/internal/worker"
	"fmt"
	"log"
	"time"
)

func main() {
	log.Printf("Startujemy migrator poczty...")
	cfg, err := config.LoadConfig("./config.json")
	if err != nil {
		log.Fatalf("Błąd otwirania pliku config. Zakończenie programu. Error: %v\n", err)
	}

	fmt.Printf("%v\n", cfg)

	emails := []models.Email{
		{
			UID:       1,
			MessageID: "<abc123@example.com>",
			Subject:   "Testowy email",
			From:      "nadawca@example.com",
			To:        []string{"odbiorca@example.com"},
			Date:      time.Now(),
			Body:      []byte("Treść testowego emaila."),
			Flags:     []string{"\\Seen"},
			Folder:    "INBOX",
		},
		{
			UID:       2,
			MessageID: "<def456@example.com>",
			Subject:   "Drugi testowy email",
			From:      "nadawca@example.com",
			To:        []string{"odbiorca@example.com"},
			Date:      time.Now(),
			Body:      []byte("Treść drugiego testowego emaila."),
			Flags:     []string{},
			Folder:    "INBOX",
		},
	}

	emailClient := imapclient.NewCurlIMAPClient(
		cfg.Source.Server,
		cfg.Source.Login,
		cfg.Source.Password,
		cfg.Source.Port,
	)

	ids, err := emailClient.FetchUIDs("INBOX")
	if err != nil {
		log.Fatalf("Błąd Fetchowania UIDs: %v\n", err)
	}

	log.Printf("Otrzymane wartosci ID: %v", ids)

	if err := worker.StartProcessing(4, emails); err != nil {
		log.Fatalf("Błąd przetwarzania: %v\n", err)
	}
}
