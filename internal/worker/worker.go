package worker

import (
	"filip-mail-migrator/internal/imapclient"
	"filip-mail-migrator/internal/logger"
	"filip-mail-migrator/internal/models"
	"sync"
)

const previewMaxLen = 100

func worker(id int, tasks <-chan models.Email, results chan<- models.MigrationResult, wg *sync.WaitGroup, client *imapclient.CurlIMAPClient) {
	defer wg.Done()

	for task := range tasks {
		logger.WorkerInfo(id, "Pobieram maila UID: %d...", task.UID)

		rawBody, err := client.FetchMessage("INBOX", task.UID)

		result := models.MigrationResult{UID: task.UID}
		if err == nil {
			result.Success = true
			preview := rawBody
			if len(preview) > previewMaxLen {
				preview = preview[:previewMaxLen]
			}

			logger.WorkerSuccess(id, "FETCH %v zakończony pomyślnie. Początek treści: %v", task.UID, preview)
			results <- result
		} else {
			result.Error = err
			logger.WorkerError(id, "FETCH %v zakończony z błędem: %v", task.UID, err)
		}
	}

	logger.WorkerDone(id)
}
