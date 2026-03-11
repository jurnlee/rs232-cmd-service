package executor

import (
	"context"
	"fmt"
	"os/exec"
)

type ShutdownExecutor struct{}

func NewShutdownExecutor() *ShutdownExecutor {
	return &ShutdownExecutor{}
}

func (e *ShutdownExecutor) Execute(ctx context.Context) error {
	cmd := exec.CommandContext(ctx, "shutdown", "/s", "/t", "0", "/f")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("shutdown command failed: %w, output=%s", err, string(output))
	}
	return nil
}
