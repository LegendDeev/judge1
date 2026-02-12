package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"codeexec-worker/config"
	"codeexec-worker/models"

	"github.com/go-redis/redis/v8"
)

type Queue struct {
	client    *redis.Client
	queueName string
	ctx       context.Context
}

func NewQueue(cfg *config.Config) (*Queue, error) {
	client := redis.NewClient(&redis.Options{
		Addr:         fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port),
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		MaxRetries:   3,
	})

	ctx := context.Background()
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis connection failed: %w", err)
	}

	return &Queue{
		client:    client,
		queueName: cfg.QueueName,
		ctx:       ctx,
	}, nil
}

func (q *Queue) Dequeue(timeout time.Duration) (*models.Job, error) {
	result, err := q.client.BRPop(q.ctx, timeout, q.queueName).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, fmt.Errorf("dequeue error: %w", err)
	}

	if len(result) < 2 {
		return nil, fmt.Errorf("invalid queue response")
	}

	var job models.Job
	if err := json.Unmarshal([]byte(result[1]), &job); err != nil {
		return nil, fmt.Errorf("failed to unmarshal job: %w", err)
	}

	return &job, nil
}

func (q *Queue) Close() error {
	return q.client.Close()
}
