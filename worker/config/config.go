package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Redis        RedisConfig
	Database     DatabaseConfig
	Executor     ExecutorConfig
	QueueName    string
	PollInterval time.Duration
	WorkerID     string
}

type RedisConfig struct {
	Host string
	Port int
}

type DatabaseConfig struct {
	Host     string
	Port     int
	Database string
	User     string
	Password string
}

type ExecutorConfig struct {
	WorkDir          string
	ExecutionTimeout time.Duration
	MemoryLimitMB    int
	CPUShares        int
	PIDs             int
}

func Load() *Config {
	return &Config{
		Redis: RedisConfig{
			Host: getEnv("REDIS_HOST", "redis"),
			Port: getEnvInt("REDIS_PORT", 6379),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "postgres"),
			Port:     getEnvInt("DB_PORT", 5432),
			Database: getEnv("DB_NAME", "codeexec"),
			User:     getEnv("DB_USER", "codeexec"),
			Password: getEnv("DB_PASSWORD", "changeme"),
		},
		Executor: ExecutorConfig{
			WorkDir:          getEnv("WORK_DIR", "/tmp/codeexec"),
			ExecutionTimeout: time.Duration(getEnvInt("EXECUTION_TIMEOUT_SECONDS", 15)) * time.Second,
			MemoryLimitMB:    getEnvInt("MEMORY_LIMIT_MB", 2048),  // 2GB for Go
			CPUShares:        getEnvInt("CPU_SHARES", 1024),
			PIDs:             getEnvInt("PIDS_LIMIT", 1024), 
		},
		QueueName:    getEnv("QUEUE_NAME", "code_execution_queue"),
		PollInterval: time.Duration(getEnvInt("POLL_INTERVAL_MS", 1000)) * time.Millisecond,
		WorkerID:     getEnv("WORKER_ID", "worker-1"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}
