package worker

import (
	"filip-mail-migrator/internal/models"
	"fmt"
	"sync"
	"time"
)

func worker(id int, tasks <-chan models.Email, results chan<- models.MigrationResult, wg *sync.WaitGroup) {
	defer wg.Done()

	for task := range tasks {
		fmt.Printf("[WORKER %v] Przyjałem zadanie.\n", id)

		time.Sleep(500 * time.Millisecond)

		results <- models.MigrationResult{UID: task.UID, Success: true, Error: nil}
	}

	fmt.Printf("[WORKER %v] Kanał zamkniety\n", id)

}
