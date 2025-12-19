# Contributing to go-smart-deduper

Thank you for considering contributing to go-smart-deduper! This document provides guidelines for contributing to the project.

## Development Setup

1. Fork the repository
2. Clone your fork:
   ```bash
   git clone https://github.com/YOUR_USERNAME/go-smart-deduper.git
   cd go-smart-deduper
   ```

3. Install dependencies:
   ```bash
   go mod download
   ```

4. Build the project:
   ```bash
   make build
   ```

## Running Tests

Run all tests:
```bash
make test
```

Run tests with coverage:
```bash
make test-coverage
```

Run specific package tests:
```bash
go test ./pkg/scanner/... -v
```

## Code Style

- Follow standard Go conventions
- Use `gofmt` to format your code
- Run `make fmt` before committing
- Keep functions focused and testable
- Add comments for exported functions and types

## Making Changes

1. Create a feature branch:
   ```bash
   git checkout -b feature/your-feature-name
   ```

2. Make your changes
3. Add tests for new functionality
4. Run tests and ensure they pass
5. Commit your changes with clear messages:
   ```bash
   git commit -m "Add feature: description"
   ```

6. Push to your fork:
   ```bash
   git push origin feature/your-feature-name
   ```

7. Create a Pull Request

## Pull Request Guidelines

- Write clear, descriptive titles
- Include a detailed description of changes
- Reference related issues
- Ensure all tests pass
- Update documentation if needed
- Keep PRs focused on a single feature/fix

## Testing Guidelines

- Write unit tests for all new functions
- Test edge cases and error conditions
- Maintain or improve code coverage
- Use table-driven tests where appropriate

## Documentation

- Update README.md for user-facing changes
- Add inline comments for complex logic
- Update examples if CLI changes
- Keep documentation clear and concise

## Reporting Bugs

When reporting bugs, please include:
- Go version
- Operating system
- Steps to reproduce
- Expected vs actual behavior
- Error messages or logs

## Feature Requests

We welcome feature requests! Please:
- Check if the feature already exists
- Provide a clear use case
- Explain the expected behavior
- Consider implementation complexity

## Code Review Process

1. All PRs require review before merging
2. Address review comments promptly
3. Keep discussions professional and constructive
4. Be open to feedback and suggestions

## License

By contributing, you agree that your contributions will be licensed under the MIT License.

## Questions?

Feel free to open an issue for questions or discussions about contributing.

Thank you for contributing to go-smart-deduper!
