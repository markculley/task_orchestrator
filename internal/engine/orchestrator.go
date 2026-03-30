package engine

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/exec"
	"sync"
	"time"

	"github.com/markculley/task_orchestrator/internal/models"
)

// Orchestrate create two buffer channels with the same number of values as there are tasks.
// When you first start using channels and go, it is easy you get confused between the channel
// and the number of values in the channel. Other words, you don't create an array of channels.
func Orchestrate(ctx context.Context, tasks []models.Task, poolSize int) error {
	if len(tasks) == 0 {
		return errors.New("no tasks found")
	}
	var wg sync.WaitGroup

	// Create 2 buffered channels. We will later pass a tasks index on them
	toWorker := make(chan int, poolSize)
	fromWorker := make(chan int, poolSize)

	// loop over the worker pool, creating 'poolSize' workers
	// that will work on the Job together. idx is the worker id
	for idx := 0; idx < poolSize; idx++ {

		wg.Go(func() {
			worker(idx, ctx, tasks, toWorker, fromWorker)
		})
	}

	// Send an index to tasks as a signal to start all jobs
	// Only one will be picked up by each worker at a time, of course
	for s := 0; s < len(tasks); s++ {
		toWorker <- s
	}
	// this only prevents data being sent. It does not tear down toWorker
	close(toWorker)

	// wait on each task to complete
	for t := 0; t < len(tasks); t++ {
		idx := <-fromWorker
		slog.Info("worker finished", "worker", idx)
	}

	// wait on all workers (not tasks!) to finish
	slog.Info("Wait for tasks to complete", "task count", len(tasks), "pool size", poolSize)
	wg.Wait()
	slog.Info("tasks completed")
	return nil
}

// worker runs concurrently in a Go Routine
// As you can see each worker has access to all tasks and both channels
// id
func worker(id int, parentCtx context.Context, tasks []models.Task, toWorker <-chan int, fromWorker chan<- int) {
	slog.Info("worker starting", "worker", id)

	// Notice that worker() blocks on the next line, waiting for a signal (int value).
	// Once the channel is signaled the channel value is atomically removed from the toJob channel
	for idx := range toWorker {
		var task = &tasks[idx]

		// Duration is nanoseconds
		d := time.Duration(task.DeadlineSeconds) * time.Second

		// this context will set a timeout for each task
		ctx, cancel := context.WithTimeout(parentCtx, d)

		slog.Info("Starting task...", "worker", id, "Task index", idx, "Task", tasks[idx])

		cmd := exec.CommandContext(ctx, task.BinPath, task.Args...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Run(); err != nil {
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				slog.Error("task deadline expired", "worker", id, "Task index", idx, "msg", err)
			}
			if errors.Is(err, context.Canceled) {
				slog.Error("task was cancelled", "worker", id, "Task index", idx, "msg", err)
			}
		}
		cancel()
		fromWorker <- idx
	}

	slog.Info("worker exiting", "worker", id)
}
