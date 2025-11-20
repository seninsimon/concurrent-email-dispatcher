package main

import (
	"fmt"
	"server/internal/models"
	"server/internal/worker"
	"sync"
)

func main() {
	jobs := make(chan models.EmailJob, 100)
	results := make(chan string, 100)
	//generate 100 jobs concurrently
	go generatejobs(1000, jobs)
	var wg sync.WaitGroup
	worker.StartWorkerPool(5, jobs, results, &wg)
	//close results after all workers are done
	go func() {
		wg.Wait()
		close(results)
	}()
	for res := range results {
		fmt.Println(res)
	}
	fmt.Println("jobs generated , next-> worker pool")
}
func generatejobs(count int, jobs chan<- models.EmailJob) {
	for i := 1; i <= count; i++ {
		job := models.EmailJob{
			ID:      i,
			To:      fmt.Sprintf("user%d@gmail.com", i),
			Subject: "welocme",
			Message: "hellow from your go concorrent system",
		}
		jobs <- job //send job into channel
	}
	close(jobs)
}
