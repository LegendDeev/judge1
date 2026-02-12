package models

type Job struct {
	SubmissionID string `json:"submission_id"`
	Language     string `json:"language"`
	SourceCode   string `json:"source_code"`
	Stdin        string `json:"stdin"`
	QueuedAt     int64  `json:"queued_at"`
}

type ExecutionResult struct {
	Status          string `json:"status"`
	Stdout          string `json:"stdout"`
	Stderr          string `json:"stderr"`
	CompileOutput   string `json:"compile_output"`
	ExitCode        int    `json:"exit_code"`
	ExecutionTimeMs int64  `json:"execution_time_ms"`
	MemoryKB        int64  `json:"memory_kb"`
	ErrorMessage    string `json:"error_message"`
}
