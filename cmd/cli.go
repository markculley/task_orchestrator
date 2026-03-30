package main

import (
	"context"
	"encoding/json"
	"flag"
	"log/slog"
	"os"
	"os/signal"

	"github.com/markculley/task_orchestrator/internal/engine"
	"github.com/markculley/task_orchestrator/internal/models"
)

func readTasks(configFile string) []models.Task {
	if !engine.IsValidFilePath(configFile) {
		slog.Error("Invalid path", "file", configFile)
		os.Exit(-1)
	}
	bytes, err := os.ReadFile(configFile)
	if err != nil {
		slog.Error("could not read config file:", "msg", err.Error())
		os.Exit(-1)
	}

	var tasks models.ConfigTasks
	err = json.Unmarshal(bytes, &tasks)
	if err != nil {
		slog.Error("could not unmarshal config file:", "msg", err.Error())
		os.Exit(-1)
	}

	return tasks.Tasks
}

func main() {
	slog.Info("tasko cli starting...")

	// Define flags
	var configFile = flag.String("c", "config.json", "config file")
	flag.Parse()

	tasks := readTasks(*configFile)
	if !engine.ValidateTasks(tasks) {
		slog.Error("tasks validation failed")
		os.Exit(-1)
	}

	// when this program is sent an interrupt signal, downstream contexts will firec cancel()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	err := engine.Orchestrate(ctx, tasks, 3)
	if err != nil {
		return
	}

	slog.Info("tasko runOrchestrator finished")
}
