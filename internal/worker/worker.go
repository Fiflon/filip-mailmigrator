package worker

import (
	"filip-mail-migrator/internal/imapclient"
	"filip-mail-migrator/internal/logger"
	"filip-mail-migrator/internal/models"
	"io"
	"sync"
)

func worker(id int, tasks <-chan models.Email, results chan<- models.MigrationResult, wg *sync.WaitGroup, imapSourceClient *imapclient.CurlIMAPClient, imapDestinationClient *imapclient.CurlIMAPClient) {
	defer wg.Done()

	for task := range tasks {
		logger.WorkerInfo(id, "Pobieram maila UID: %d...", task.UID)

		size, err := imapSourceClient.FetchMessageSize("INBOX", task.UID)
		if err != nil {
			logger.WorkerError(id, "Błąd pobierania rozmiaru UID %v: %v", task.UID, err)
			results <- models.MigrationResult{UID: task.UID, Error: err}
			continue
		}

		pr, pw := io.Pipe()

		go func() {
			err := imapSourceClient.FetchMessageStream("INBOX", task.UID, pw)
			pw.CloseWithError(err)
		}()

		err = imapDestinationClient.AppendMessage("INBOX", pr, size)
		result := models.MigrationResult{UID: task.UID}
		if err == nil {
			result.Success = true
			logger.WorkerSuccess(id, "FETCH %v zakończony pomyślnie", task.UID)
			results <- result
		} else {
			result.Error = err
			logger.WorkerError(id, "FETCH %v zakończony z błędem: %v", task.UID, err)
		}
	}

	logger.WorkerDone(id)
}
