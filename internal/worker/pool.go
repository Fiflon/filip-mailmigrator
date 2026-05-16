package worker

import (
	"errors"
	"filip-mail-migrator/internal/imapclient"
	"filip-mail-migrator/internal/logger"
	"filip-mail-migrator/internal/models"
	"sync"
)

func StartProcessing(numOfWorkers int, emails []models.Email, imapClient *imapclient.CurlIMAPClient) error {

	if len(emails) < 1 {
		return errors.New("number of emails can't be less than 1")
	}

	if numOfWorkers < 1 {
		return errors.New("number of workers can't be less than 1")
	}

	tasks := make(chan models.Email, 100)
	results := make(chan models.MigrationResult, 100)

	var wg sync.WaitGroup

	for i := 0; i < numOfWorkers; i++ {
		wg.Add(1)
		go worker(i, tasks, results, &wg, imapClient)
	}

	for _, email := range emails {
		tasks <- email
	}

	close(tasks)

	go func() {
		wg.Wait()
		close(results)
	}()

	for result := range results {
		if result.Error != nil {
			logger.Error("Odebrano error zadania %v: %v", result.UID, result.Error)
		} else {
			logger.Success("Odebrano pozytywny result zadania %v: %v", result.UID, result.Success)
		}
	}

	return nil

}
