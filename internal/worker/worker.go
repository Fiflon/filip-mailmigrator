package worker

import (
	"filip-mail-migrator/internal/imapclient"
	"filip-mail-migrator/internal/models"
	"fmt"
	"log"
	"sync"
)

const previewMaxLen = 100

func worker(id int, tasks <-chan models.Email, results chan<- models.MigrationResult, wg *sync.WaitGroup, client *imapclient.CurlIMAPClient) {
	defer wg.Done()

	for task := range tasks {
		fmt.Printf("[WORKER %v] Pobieram maila UID: %d...\n", id, task.UID)

		rawBody, err := client.FetchMessage("INBOX", task.UID)

		result := models.MigrationResult{UID: task.UID}
		if err == nil {
			result.Success = true
			preview := rawBody
			if len(preview) > previewMaxLen {
				preview = preview[:previewMaxLen]
			}

			log.Printf("[WORKER %v] FETCH %v zakończony pomyślnie. Początek treści: %v", id, task.UID, preview)
			results <- result
		} else {
			result.Error = err
			log.Printf("[WORKER %v] FETCH %v zakończony z błędem. Początek treści: %v", id, task.UID, err)

		}
	}

	fmt.Printf("[WORKER %v] Kanał zamkniety\n", id)

}
