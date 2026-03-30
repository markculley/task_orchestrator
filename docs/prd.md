## The Architecture: One Core, Two Entry Points

Instead of two separate projects, build one core library that handles the "Orchestration" logic. Then, create two distinct `main` packages:

1. **The CLI (`cmd/orchestrator-cli`):** For quick, local task execution.
2. **The API (`cmd/orchestrator-server`):** A RESTful (or gRPC) service that allows remote task submission and status monitoring.

## CLI

1. **Concurrency:** Use a worker pool pattern to process tasks (e.g., fetching data from an API or processing local files) concurrently.
2. **Interfaces:** Define a `Task` interface so your runner can execute different types of work (HTTP calls, Shell commands, etc.).
3. **Context:** Use the `context` package to handle timeouts and graceful shutdowns (a very common interview topic).
4. **Error Handling:** Implement custom error types and demonstrate Go's explicit error-checking philosophy.
5. **Testing:** Use Go's built-in `testing` package with **Table-Driven Tests**.

---

### Key Senior-Level Features to Include

- **Concurrency:** Use a worker pool pattern to process tasks (e.g., fetching data from an API or processing local files) concurrently.
- **Interfaces:** Define a Task interface so your runner can execute different types of work (HTTP calls, Shell commands, etc.).
- **Context:** Use the context package to handle timeouts and graceful shutdowns (a very common interview topic).
- **Error Handling:** Implement custom error types and demonstrate Go's explicit error-checking philosophy.
- **Testing:** Use Go's built-in testing package with Table-Driven Tests.
- **Shared Core:** Both the CLI and Server should use the same `internal/worker` package. This proves you know how to write reusable, decoupled Go code.
- **Middleware & Interceptors:** In the HTTP server, implement custom middleware for logging and recovery. This is where you show you care about "production-ready" code.
- **The "Stop" Signal:** Use `os/signal` and `context` to ensure that when you `Ctrl+C` the server (or the CLI), it finishes its current tasks before exiting. This "Graceful Shutdown" is a classic interview question.
- **Structured Logging:** Use the standard library's `slog` (introduced in Go 1.21). It shows you're up-to-date with the modern Go ecosystem.