# Contributing to Bloblin

Thank you for your interest in contributing to Bloblin!

We welcome contributions that improve the project, whether through bug fixes, new features, documentation, or feedback.

## Getting Started

1. Fork the repository.
2. Clone your fork locally.
3. Create a branch from `dev`.
4. Make your changes.
5. Run the required checks.
6. Submit a pull request targeting `dev`.

## Development Guidelines

- Follow standard Go conventions.
- Keep implementations simple and maintainable.
- Write tests for new functionality and bug fixes.
- Avoid unrelated changes in pull requests.
- Never commit credentials, secrets, or local database files.

## Branch Naming

Use descriptive branch names:

- `feat/object-upload`
- `fix/bucket-validation`
- `docs/api-reference`
- `refactor/storage-engine`

## Commit Messages

Follow the Conventional Commits convention.

Examples:

- `feat: implement object upload`
- `fix: handle duplicate bucket names`
- `docs: update installation guide`
- `refactor: simplify storage interface`
- `test: add bucket integration tests`

## Validation

Before submitting a pull request, make sure the following commands pass:

```bash
go fmt ./...
go vet ./...
go test ./...
go build ./...
```

## Pull Requests

Keep pull requests focused and provide a clear description of the changes, their purpose, and how they were tested.

The `main` branch is reserved for reviewed and validated changes.

## Reporting Issues

Use GitHub Issues to report bugs, suggest improvements, or discuss new features.

## Documentation

Documentation contributions belong in the [Bloblin documentation repository](https://github.com/bloblin-io/docs).

## License

By contributing to Bloblin, you agree that your contributions are licensed under the Apache License 2.0.