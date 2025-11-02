# Contributing to CommitAI

Thank you for your interest in contributing to CommitAI! This document provides guidelines and instructions for contributing.

## Development Setup

1. **Clone the repository:**
   ```bash
   git clone https://github.com/commitai/commitai.git
   cd commitai
   ```

2. **Install dependencies:**
   ```bash
   go mod download
   ```

3. **Build the project:**
   ```bash
   make build
   # or
   go build -o commitai ./cmd/commitai
   ```

4. **Run tests:**
   ```bash
   make test
   # or
   go test ./...
   ```

## Code Style

- Follow [Effective Go](https://golang.org/doc/effective_go.html) guidelines
- Use `gofmt` to format code (automated in Makefile)
- Keep functions small and focused
- Add comments for exported functions and types
- Write tests for new features

## Adding a New AI Provider

To add support for a new AI provider:

1. **Implement the Provider interface** in `pkg/ai/provider.go`:
   ```go
   type YourProvider struct {
       apiKey  string
       baseURL string
   }
   
   func (p *YourProvider) Generate(ctx context.Context, prompt, model string) (string, error) {
       // Implementation
   }
   ```

2. **Add factory function:**
   ```go
   func NewYourProvider(apiKey string) *YourProvider {
       return &YourProvider{
           apiKey:  apiKey,
           baseURL: "https://api.example.com/v1",
       }
   }
   ```

3. **Register in `NewProvider`:**
   ```go
   case "yourprovider":
       return NewYourProvider(apiKey), nil
   ```

4. **Add tests** in `pkg/ai/provider_test.go`

5. **Update documentation** in README.md

## Testing Guidelines

- Write unit tests for all new features
- Test error cases, not just happy paths
- Use table-driven tests when appropriate
- Mock external dependencies (AI providers, file system, etc.)
- Ensure tests pass in CI environment

## Commit Message Convention

CommitAI uses Conventional Commits for its own commits:

- `feat:` New feature
- `fix:` Bug fix
- `docs:` Documentation changes
- `test:` Test additions/changes
- `refactor:` Code refactoring
- `chore:` Maintenance tasks

## Pull Request Process

1. **Create a feature branch:**
   ```bash
   git checkout -b feature/your-feature-name
   ```

2. **Make your changes** with clear commits

3. **Run tests and checks:**
   ```bash
   make check
   ```

4. **Push to your fork:**
   ```bash
   git push origin feature/your-feature-name
   ```

5. **Create a Pull Request** with:
   - Clear description of changes
   - Reference to any related issues
   - Test coverage information

## Security Considerations

- Never commit API keys or secrets
- Review file permissions and storage implementation carefully
- Test with real providers in isolated environment only
- Report security issues privately

## Questions?

Open an issue or reach out to maintainers for guidance.
