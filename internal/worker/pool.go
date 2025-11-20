package worker

import (
	"fmt"
	"server/internal/models"
	"sync"
	"time"
)

func StartWorkerPool(workerCount int, jobs <-chan models.EmailJob, results chan<- string, wg *sync.WaitGroup) {
	for w := 1; w <= workerCount; w++ {
		wg.Add(1)

		go func(workerID int) {
			defer wg.Done()

			for job := range jobs {
				time.Sleep(50 * time.Millisecond)

				msg := fmt.Sprintf("worker %d processed email job Id %d for %s",
					workerID, job.ID, job.To)

				results <- msg
			}

		}(w)

	}
}
