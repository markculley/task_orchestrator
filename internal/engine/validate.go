package engine

import (
	"errors"
	"log/slog"
	"os"

	"github.com/markculley/task_orchestrator/internal/models"
)

func IsValidFilePath(binPath string) bool {
	slog.Info("validating...", "file", binPath)
	if binPath == "" {
		slog.Error("file is empty")
		return false
	}
	info, err := os.Stat(binPath)
	if errors.Is(err, os.ErrNotExist) {
		slog.Error("file does not exist")
		return false
	}
	if err != nil {
		slog.Error("file is invalid:", "msg", err.Error())
		return false
	}
	if info.IsDir() {
		slog.Error("file is directory")
		return false
	}
	return true
}

func ValidateTasks(tasks []models.Task) bool {
	if tasks == nil {
		slog.Error("No tasks to validate")
		return false
	}
	isValid := true
	for _, task := range tasks {
		if !IsValidFilePath(task.BinPath) {
			isValid = true
		}
	}
	return isValid
}
