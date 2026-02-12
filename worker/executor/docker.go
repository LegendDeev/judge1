package executor

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"os/exec"
	"strings"
	"time"

	"codeexec-worker/config"
	"codeexec-worker/models"
)

type Executor struct {
	config *config.Config
}

func NewExecutor(cfg *config.Config) *Executor {
	return &Executor{config: cfg}
}

func (e *Executor) Execute(job *models.Job) *models.ExecutionResult {
	langCfg, exists := Languages[job.Language]
	if !exists {
		return &models.ExecutionResult{
			Status:       "error",
			ErrorMessage: fmt.Sprintf("unsupported language: %s", job.Language),
		}
	}

	result := &models.ExecutionResult{Status: "completed"}
	startTime := time.Now()

	// Create sandbox container
	containerID, createErr := e.createSandboxContainer(langCfg.Image)
	if createErr != nil {
		return &models.ExecutionResult{
			Status:       "error",
			ErrorMessage: fmt.Sprintf("failed to create sandbox container: %v", createErr),
		}
	}
	defer e.removeContainer(containerID)

	// Write source code into container via stdin
	writeCmd := []string{"sh", "-c", fmt.Sprintf("cat > /code/%s", langCfg.SourceFile)}
	if err := e.execInContainerWithStdin(containerID, writeCmd, []byte(job.SourceCode), 5*time.Second); err != nil {
		return &models.ExecutionResult{
			Status:       "error",
			ErrorMessage: fmt.Sprintf("failed to write source into container: %v", err),
		}
	}

	// Write stdin file if provided
	if job.Stdin != "" {
		writeStdinCmd := []string{"sh", "-c", "cat > /code/stdin.txt"}
		if err := e.execInContainerWithStdin(containerID, writeStdinCmd, []byte(job.Stdin), 5*time.Second); err != nil {
			return &models.ExecutionResult{
				Status:       "error",
				ErrorMessage: fmt.Sprintf("failed to write stdin file into container: %v", err),
			}
		}
	}

	// Compile if needed
	if langCfg.NeedsCompile {
		compileCmd := langCfg.CompileCmd
		compileRes := e.execInContainer(containerID, compileCmd, nil, 30*time.Second)

		result.CompileOutput = compileRes.Stdout + compileRes.Stderr
		if compileRes.ExitCode != 0 {
			result.Status = "compilation_error"
			result.Stderr = compileRes.Stderr
			result.ExitCode = compileRes.ExitCode
			return result
		}

		// Make compiled binary executable (only for native binaries, not JVM bytecode)
		// Check if RunCmd uses /tmp/program (native binary languages like C, C++, Rust, Go)
		needsChmod := false
		for _, arg := range langCfg.RunCmd {
			if strings.Contains(arg, "/tmp/program") {
				needsChmod = true
				break
			}
		}

		if needsChmod {
			chmodCmd := []string{"chmod", "+x", "/tmp/program"}
			chmodRes := e.execInContainer(containerID, chmodCmd, nil, 5*time.Second)
			if chmodRes.ExitCode != 0 {
				result.Status = "error"
				result.ErrorMessage = "failed to make binary executable"
				result.Stderr = chmodRes.Stderr
				return result
			}
		}
	}


	// Run program
	var stdinData []byte
	if job.Stdin != "" {
		stdinData = []byte(job.Stdin)
	}

	// Wrap command in shell for proper execution
	runCmd := langCfg.RunCmd
	if langCfg.NeedsCompile {
		// For compiled languages, wrap in shell
		runCmd = []string{"sh", "-c", strings.Join(langCfg.RunCmd, " ")}
	}

	execRes := e.execInContainer(containerID, runCmd, stdinData, e.config.Executor.ExecutionTimeout)

	executionTime := time.Since(startTime)

	result.Stdout = execRes.Stdout
	result.Stderr = execRes.Stderr
	result.ExitCode = execRes.ExitCode
	result.ExecutionTimeMs = executionTime.Milliseconds()

	if execRes.TimedOut {
		result.Status = "timeout"
		result.ErrorMessage = "execution time limit exceeded"
	} else if execRes.ExitCode != 0 {
		result.Status = "runtime_error"
	}

	return result
}

type dockerResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
	TimedOut bool
}

func (e *Executor) createSandboxContainer(image string) (string, error) {
	args := []string{
		"create",
		"--network=none",
		"--read-only",
		"--tmpfs", "/tmp:rw,exec,nosuid,size=10m",
		"--tmpfs", "/code:rw,nosuid,size=10m",
		"--tmpfs", "/root:rw,nosuid,size=5m",
		"--memory", fmt.Sprintf("%dm", e.config.Executor.MemoryLimitMB),
		"--memory-swap", fmt.Sprintf("%dm", e.config.Executor.MemoryLimitMB),
		"--cpu-shares", fmt.Sprintf("%d", e.config.Executor.CPUShares),
		"--pids-limit", fmt.Sprintf("%d", e.config.Executor.PIDs),
		"--ulimit", "nproc=64:64",
		"--ulimit", "fsize=10485760:10485760",
		"--cap-drop=ALL",
		"--security-opt=no-new-privileges",
		"-w", "/code",
		image,
		"sleep", "600",
	}

	out := &bytes.Buffer{}
	cmd := exec.Command("docker", args...)
	cmd.Stdout = out
	cmd.Stderr = out

	log.Printf("Executor: docker %s", strings.Join(cmd.Args, " "))
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("docker create failed: %v, output=%s", err, out.String())
	}

	containerID := strings.TrimSpace(out.String())
	
	// Start the container
	startCmd := exec.Command("docker", "start", containerID)
	if err := startCmd.Run(); err != nil {
		return "", fmt.Errorf("docker start failed: %v", err)
	}
	
	return containerID, nil
}

func (e *Executor) removeContainer(containerID string) {
	cmd := exec.Command("docker", "rm", "-f", containerID)
	_ = cmd.Run()
}

func (e *Executor) execInContainerWithStdin(containerID string, cmdSlice []string, stdin []byte, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	args := []string{"exec", "-i", containerID}
	args = append(args, cmdSlice...)

	cmd := exec.CommandContext(ctx, "docker", args...)
	cmd.Stdin = bytes.NewReader(stdin)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	log.Printf("Executor: docker %s (with stdin)", strings.Join(cmd.Args, " "))

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("exec failed: %v, stderr=%s", err, stderr.String())
	}
	return nil
}

func (e *Executor) execInContainer(containerID string, cmdSlice []string, stdin []byte, timeout time.Duration) *dockerResult {
	ctx, cancel := context.WithTimeout(context.Background(), timeout+5*time.Second)
	defer cancel()

	args := []string{"exec"}
	if stdin != nil {
		args = append(args, "-i")
	}
	args = append(args, containerID)
	args = append(args, cmdSlice...)

	cmd := exec.CommandContext(ctx, "docker", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}

	log.Printf("Executor: docker %s", strings.Join(cmd.Args, " "))

	err := cmd.Run()
	timedOut := ctx.Err() == context.DeadlineExceeded

	exitCode := 0
	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			exitCode = exitError.ExitCode()
		} else if timedOut {
			exitCode = 124
		} else {
			exitCode = 1
		}
	}

	return &dockerResult{
		Stdout:   strings.TrimSpace(stdout.String()),
		Stderr:   strings.TrimSpace(stderr.String()),
		ExitCode: exitCode,
		TimedOut: timedOut,
	}
}
