# CommitAI Project Structure

Complete file structure and code organization for the CommitAI project.

## Directory Tree

```
commitai/
├── cmd/
│   └── commitai/
│       └── main.go                 # Application entry point
│
├── internal/                        # Internal packages (private API)
│   ├── cli/
│   │   ├── root.go                 # Root command setup (Cobra)
│   │   ├── init.go                 # Git hook installation command
│   │   ├── config.go               # Configuration management commands
│   │   ├── generate.go             # Commit message generation command
│   │   └── version.go              # Version display command
│   │
│   ├── config/
│   │   ├── config.go               # Config struct and manager interface
│   │   └── config_test.go          # Config manager tests
│   │
│   ├── git/
│   │   ├── git.go                   # Git operations (hooks, diff)
│   │   └── git_test.go             # Git operations tests
│   │
│   └── ai/
│       ├── client.go                # AI client with retry logic
│       └── client_test.go           # AI client tests
│
├── pkg/                             # Reusable packages (public API)
│   ├── config/
│   │   ├── storage.go              # Configuration storage implementation
│   │   └── storage_test.go         # Storage tests
│   │
│   ├── git/                         # Git utilities (reserved for future)
│   │
│   └── ai/
│       ├── provider.go              # AI provider interface and implementations
│       └── provider_test.go         # Provider tests
│
├── go.mod                           # Go module definition
├── go.sum                           # Dependency checksums
├── Makefile                         # Build automation
├── .gitignore                       # Git ignore rules
│
└── Documentation/
    ├── README.md                    # User documentation
    ├── ARCHITECTURE.md              # Architecture and design docs
    ├── CONTRIBUTING.md              # Contribution guidelines
    ├── EXAMPLES.md                  # Usage examples
    └── PROJECT_STRUCTURE.md         # This file
```

## File Descriptions

### Entry Point

- **`cmd/commitai/main.go`**: Bootstraps the CLI application, configures logging, and executes the root command.

### CLI Commands (`internal/cli/`)

- **`root.go`**: Defines the root Cobra command and assembles all subcommands.
- **`init.go`**: Implements `commitai init` to install Git prepare-commit-msg hook.
- **`config.go`**: Implements `commitai config` subcommands:
  - `set`: Save configuration
  - `get`: Display current configuration (masked)
  - `remove`: Delete configuration
- **`generate.go`**: Implements `commitai generate` to create commit messages from staged diffs.
- **`version.go`**: Displays version information.

### Configuration (`internal/config/`, `pkg/config/`)

- **`internal/config/config.go`**: High-level config manager interface.
- **`pkg/config/storage.go`**: Low-level configuration storage:
  - JSON format
  - Restricted file permissions (0600)
  - Simple save/load operations

### Git Integration (`internal/git/`)

- **`git.go`**: Git operations:
  - `FindGitDir()`: Locate .git directory
  - `InstallHook()`: Create prepare-commit-msg hook
  - `GetStagedDiff()`: Retrieve staged changes
  - `InsertCommitMessage()`: Insert message into commit file

### AI Integration (`internal/ai/`, `pkg/ai/`)

- **`internal/ai/client.go`**: High-level AI client with:
  - Retry logic with exponential backoff
  - Context cancellation support
  - Error handling
  - Structured logging

- **`pkg/ai/provider.go`**: Provider implementations:
  - `Provider` interface
  - `OpenAIProvider`: OpenAI API integration
  - `AnthropicProvider`: Anthropic/Claude API integration
  - `OpenRouterProvider`: OpenRouter API integration
  - Factory function for provider creation

### Tests

All packages include comprehensive unit tests:
- Mock providers for AI testing
- Temporary directories for file operations
- Git integration tests (skip if git unavailable)
- JSON marshaling/unmarshaling verification

### Documentation

- **README.md**: User guide and quick start
- **ARCHITECTURE.md**: Design decisions and component details
- **CONTRIBUTING.md**: Development guidelines
- **EXAMPLES.md**: Practical usage examples
- **PROJECT_STRUCTURE.md**: This file

## Code Organization Principles

1. **Separation of Concerns**: Clear boundaries between CLI, business logic, and infrastructure
2. **Dependency Injection**: Interfaces allow easy testing and extensibility
3. **Modularity**: Internal packages for app-specific code, pkg for reusable components
4. **Security**: Restricted file permissions (0600) protect configuration from other users
5. **Error Handling**: Structured errors, retry logic, graceful degradation
6. **Testing**: Unit tests for all packages, mockable interfaces

## Build Artifacts

After building:
- `commitai` (or `commitai.exe` on Windows): The compiled binary

## Configuration Storage

- Default path: `~/.commitai/config.json`
- Override: Set `COMMITAI_CONFIG_PATH` environment variable
- Permissions: 0600 (read/write for owner only)

## Dependencies

See `go.mod` for complete dependency list. Key dependencies:
- `github.com/spf13/cobra`: CLI framework
- `github.com/rs/zerolog`: Structured logging
- Standard library: `encoding/json` for configuration storage
