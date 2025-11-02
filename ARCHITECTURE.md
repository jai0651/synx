# CommitAI Architecture

## Overview

CommitAI is a modular CLI tool built with Go that integrates with Git hooks to auto-generate semantic commit messages using AI. The architecture follows clean architecture principles with clear separation of concerns.

## Project Structure

```
commitai/
├── cmd/commitai/          # Application entry point
│   └── main.go           # CLI bootstrap and initialization
│
├── internal/             # Internal packages (not for external use)
│   ├── cli/              # CLI command implementations
│   │   ├── root.go       # Root command setup
│   │   ├── init.go       # Git hook installation
│   │   ├── config.go     # Configuration management commands
│   │   ├── generate.go   # Commit message generation
│   │   └── version.go    # Version information
│   │
│   ├── config/           # Configuration management
│   │   └── config.go     # Config struct and manager
│   │
│   ├── git/              # Git operations
│   │   └── git.go        # Git hook and diff utilities
│   │
│   └── ai/               # AI client wrapper
│       └── client.go      # AI client with retry logic
│
├── pkg/                  # Reusable packages
│   ├── config/           # Config storage
│   │   ├── storage.go    # Configuration storage implementation
│   │   └── storage_test.go
│   │
│   ├── git/              # Git utilities (currently empty, reserved for future)
│   │
│   └── ai/               # AI provider interfaces
│       ├── provider.go   # Provider interface and implementations
│       └── provider_test.go
│
├── go.mod                # Go module definition
├── go.sum                # Dependency checksums
├── Makefile              # Build automation
├── README.md             # User documentation
└── ARCHITECTURE.md       # This file
```

## Components

### 1. CLI Layer (`internal/cli/`)

The CLI layer uses [Cobra](https://github.com/spf13/cobra) for command structure:

- **Root Command**: Sets up the command tree and version info
- **Init Command**: Installs Git prepare-commit-msg hook
- **Config Command**: Manages configuration storage
- **Generate Command**: Generates commit messages from staged diffs
- **Version Command**: Displays version information

### 2. Configuration Management (`internal/config/`, `pkg/config/`)

**Security Features:**
- JSON format with restricted file permissions (0600)
- Stored in user's home directory

**Configuration Flow:**
1. User sets config via `commitai config set`
2. Config is saved as JSON to `~/.commitai/config.json`
3. File permissions set to 0600 (read/write for owner only)
4. Environment variables can override stored config

### 3. Git Integration (`internal/git/`)

**Hook Installation:**
- Creates `.git/hooks/prepare-commit-msg` script
- Script calls `commitai generate` on commit
- Preserves existing hook behavior if present

**Git Operations:**
- `FindGitDir()`: Locates .git directory
- `GetStagedDiff()`: Retrieves staged changes
- `InsertCommitMessage()`: Inserts message into commit file

### 4. AI Integration (`internal/ai/`, `pkg/ai/`)

**Provider Architecture:**
- Interface-based design for extensibility
- Multiple provider support (OpenAI, Anthropic, OpenRouter)
- Easy to add new providers

**Retry Logic:**
- Exponential backoff (1s, 2s, 4s, 8s, 16s)
- 5 maximum attempts
- No retry on client errors (4xx)
- Context-aware cancellation

**Provider Implementations:**

1. **OpenAI** (`OpenAIProvider`)
   - Endpoint: `https://api.openai.com/v1/chat/completions`
   - Default model: `gpt-3.5-turbo`
   - Customizable via `OPENAI_API_BASE`

2. **Anthropic** (`AnthropicProvider`)
   - Endpoint: `https://api.anthropic.com/v1/messages`
   - Default model: `claude-3-haiku-20240307`
   - Customizable via `ANTHROPIC_API_BASE`

3. **OpenRouter** (`OpenRouterProvider`)
   - Endpoint: `https://openrouter.ai/api/v1/chat/completions`
   - Default model: `openai/gpt-3.5-turbo`
   - Customizable via `OPENROUTER_API_BASE`

## Data Flow

### Commit Message Generation Flow

```
1. User runs: git commit (without -m)
   ↓
2. Git executes: .git/hooks/prepare-commit-msg
   ↓
3. Hook calls: commitai generate --insert --file $COMMIT_MSG_FILE
   ↓
4. Generate command:
   a. Loads config from JSON file (or uses env vars)
   b. Gets staged diff via git diff --cached
   c. Initializes AI client for configured provider
   d. Generates commit message with retry logic
   e. Inserts message into commit file
   ↓
5. Git proceeds with commit using generated message
```

### Configuration Flow

```
1. User runs: commitai config set --provider openai --api-key KEY
   ↓
2. Config command:
   a. Marshals config to JSON
   b. Saves to ~/.commitai/config.json with 0600 permissions
   ↓
3. Future commands load config:
   a. Reads JSON file
   b. Unmarshals config
   c. Returns config struct
```

## Security Considerations

1. **File Permissions**: Config files created with 0600 (user read/write only)
2. **Local Storage**: Configuration stored in user's home directory
3. **Environment Override**: Supports env vars for CI/CD scenarios
4. **Error Handling**: Proper error handling prevents credential leakage in logs

## Error Handling

- **Structured Logging**: Uses zerolog for JSON structured logs
- **Context Cancellation**: All long-running operations respect context cancellation
- **Retry Logic**: Automatic retry with exponential backoff for transient failures
- **Client Error Detection**: Distinguishes client errors (no retry) from server errors (retry)

## Testing Strategy

- **Unit Tests**: Each package has comprehensive unit tests
- **Mock Providers**: AI providers can be mocked for testing
- **Test Fixtures**: Temporary directories for file operations
- **Git Integration**: Tests use real git commands where needed (skipped if git unavailable)

## Dependencies

- **github.com/spf13/cobra**: CLI framework
- **github.com/rs/zerolog**: Structured logging
- **Standard library**: context, os, path/filepath, net/http, encoding/json

## Future Enhancements

- Custom prompt templates
- Commit message history/cache
- Multiple config profiles
- Interactive provider/model selection
- Rate limiting configuration
- Proxy support
