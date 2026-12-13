# Go Task Manager

A small dummy Go application structured with a simplified Clean Architecture, built for learning Go unit testing, mocking, test coverage, and GitHub Actions CI/CD.

## Project Structure

```text
go-task-manager/
├── cmd/
│   └── api/
│       └── main.go                 # Application entrypoint
├── internal/
│   ├── domain/
│   │   └── task.go                 # Core Task entity and domain errors
│   ├── repository/
│   │   ├── task_repository.go      # Repository interface
│   │   └── task_repository_impl.go # Repository implementation (placeholder)
│   ├── usecase/
│   │   └── task_usecase.go         # Business logic layer (placeholder)
│   └── delivery/
│       └── http/
│           └── task_handler.go     # HTTP delivery layer (placeholder)
├── go.mod
└── README.md
```

## Planned Features

- Create, read, update, and delete (CRUD) tasks via HTTP endpoints
- In-memory repository implementation for simple testing
- Unit tests across usecase, repository, and HTTP handler layers
- Mocking interfaces for isolated unit testing
- Test coverage reporting (`go test -cover`)
- Automated CI/CD pipeline with GitHub Actions

## Running

```bash
go run ./cmd/api
```

CI/CD
This project uses GitHub Actions to automate testing and building.
