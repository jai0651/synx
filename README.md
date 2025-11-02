# CommitAI

A secure local CLI tool that integrates with Git hooks to auto-generate semantic commit messages using AI.

## Features

- 🤖 **AI-Powered Commit Messages**: Automatically generate semantic commit messages from staged git diffs
- 🔒 **Secure Configuration**: Secure local storage for API keys with restricted file permissions
- 🔌 **Multi-Provider Support**: Works with OpenAI, Anthropic, OpenRouter, and other LLM providers
- ⚡ **Git Hook Integration**: Seamless integration via Git prepare-commit-msg hooks
- 🛡️ **Production-Ready**: Retry logic, rate limiting, proper error handling, and structured logging
- 📦 **Modular Architecture**: Clean separation of concerns with dependency injection

## Installation

```bash
git clone https://github.com/commitai/commitai.git
cd commitai
go build -o commitai ./cmd/commitai
sudo mv commitai /usr/local/bin/
```

## Quick Start

1. **Initialize CommitAI in your repository:**
   ```bash
   commitai init
   ```

2. **Configure your API key and provider:**
   ```bash
   commitai config set --provider openai --api-key YOUR_API_KEY --model gpt-4
   ```

3. **Generate a commit message:**
   ```bash
   git add .
   commitai generate
   ```

4. **Auto-generate on commit (via hook):**
   After running `commitai init`, commit messages will be auto-generated when you run `git commit` (without `-m`).

## Configuration

### Environment Variables

You can override configuration using environment variables:

- `COMMITAI_PROVIDER`: LLM provider (openai, anthropic, openrouter, etc.)
- `COMMITAI_API_KEY`: API key for the provider
- `COMMITAI_MODEL`: Model name to use
- `COMMITAI_CONFIG_PATH`: Custom config file path (default: `~/.commitai/config.json`)

### Config Command

```bash
# Set configuration
commitai config set --provider openai --api-key KEY --model gpt-4

# View current configuration (masks sensitive data)
commitai config get

# Remove configuration
commitai config remove
```

## Commands

- `commitai init`: Set up Git hooks for auto-generation
- `commitai config`: Manage configuration (set/get/remove)
- `commitai generate`: Generate commit message from staged changes
- `commitai version`: Show version information

## Architecture

```
commitai/
├── cmd/commitai/        # Main entry point
├── internal/
│   ├── cli/            # CLI command implementations
│   ├── config/         # Configuration management
│   ├── git/            # Git operations
│   └── ai/             # AI provider integrations
└── pkg/                 # Reusable packages
    ├── config/         # Config storage
    ├── git/            # Git utilities
    └── ai/             # AI client interfaces
```

## Security

- API keys are stored in JSON format with restricted file permissions (0600)
- Configuration files are stored in user's home directory (`~/.commitai/config.json`)
- File permissions ensure only the owner can read/write the config file

## Testing

```bash
go test ./...
```

## License

MIT
