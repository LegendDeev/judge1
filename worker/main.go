package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"codeexec-worker/config"
	"codeexec-worker/database"
	"codeexec-worker/executor"
	"codeexec-worker/queue"
)

func main() {
	log.Printf("Starting Code Execution Worker...")

	cfg := config.Load()
	log.Printf("Worker ID: %s", cfg.WorkerID)

	if err := os.MkdirAll(cfg.Executor.WorkDir, 0755); err != nil {
		log.Fatalf("Failed to create work directory: %v", err)
	}

	q, err := queue.NewQueue(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize queue: %v", err)
	}
	defer q.Close()

	db, err := database.NewDatabase(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	exec := executor.NewExecutor(cfg)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	log.Printf("Worker started. Polling queue every %v", cfg.PollInterval)

	for {
		select {
		case <-sigChan:
			log.Println("Shutdown signal received. Exiting...")
			return

		default:
			job, err := q.Dequeue(cfg.PollInterval)
			if err != nil {
				log.Printf("Queue error: %v", err)
				time.Sleep(5 * time.Second)
				continue
			}

			if job == nil {
				continue
			}

			log.Printf("Processing job: %s (language: %s)", job.SubmissionID, job.Language)

			if err := db.UpdateStatus(job.SubmissionID, "running", ""); err != nil {
				log.Printf("Failed to update status to running: %v", err)
			}

			result := exec.Execute(job)

			if err := db.UpdateResults(job.SubmissionID, result); err != nil {
				log.Printf("Failed to update results: %v", err)
				_ = db.UpdateStatus(job.SubmissionID, "error", "failed to store results")
			} else {
				log.Printf("Job completed: %s (status: %s, time: %dms)",
					job.SubmissionID, result.Status, result.ExecutionTimeMs)
			}
		}
	}
}
