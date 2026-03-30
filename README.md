# tasko — Task Orchestrator

A concurrent task orchestrator written in Go. Defines shell commands in a JSON config file and run them in parallel using a worker pool, with per-task deadlines and graceful shutdown on interrupt.

## Project Structure

```
cmd/        CLI entry point (tasko)
web/        HTTP server entry point (websvr)
internal/
  engine/   Orchestrator, worker pool, validation
  models/   Task and config types
test/
  sample_data/  Example task configs
```

## Building

```sh
make build
```

Produces two binaries in `./bin/`:
- `tasko` — CLI runner
- `websvr` — HTTP server

## Usage

```sh
./bin/tasko -c <path-to-config.json>
```

### Config Format

```json
{
  "version": "2.0.0",
  "tasks": [
    {
      "bin_path": "/bin/zsh",
      "proc_name": "my-task",
      "args": ["-c", "echo hello"],
      "deadline_seconds": 5,
      "priority": 1
    }
  ]
}
```

| Field              | Description                                      |
|--------------------|--------------------------------------------------|
| `bin_path`         | Absolute path to the executable                  |
| `proc_name`        | Human-readable task name                         |
| `args`             | Arguments passed to the executable               |
| `deadline_seconds` | Per-task timeout; task is killed if exceeded     |
| `priority`         | Informational priority (higher = more important) |

See `test/sample_data/tasks.json` for a working example.

## Key Features

- **Worker pool** — configurable concurrency via `poolSize`
- **Per-task deadlines** — uses `context.WithTimeout`; tasks are killed on expiry
- **Graceful shutdown** — `Ctrl+C` cancels the root context and stops in-flight tasks
- **Structured logging** — uses Go 1.21+ `slog`
- **Stdout/stderr passthrough** — task output streams directly to the terminal