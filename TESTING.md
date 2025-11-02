# Testing Synx

## Quick Start Testing

### 1. Build the Binary

```bash
go build -o synx ./cmd/synx
```

Or use the Makefile:
```bash
make build
```

### 2. Set Up Configuration

First, configure your API key:

```bash
./synx config set --provider openrouter --api-key YOUR_API_KEY --model gpt-4o-mini
```

Or use environment variables:
```bash
export SYNX_PROVIDER=openrouter
export SYNX_API_KEY=your_api_key_here
export SYNX_MODEL=gpt-4o-mini
```

### 3. Test Commit Message Generation

```bash
# Stage some changes
git add .

# Generate commit message
./synx generate

# Or insert into commit message file
git commit  # (if hook is installed)
```

### 4. Test Interactive Suggestions

Start the interactive mode:

```bash
./synx suggest
```

**What to test:**

1. **Type a command prefix**:
   - Type `build ` (with space)
   - Wait ~300ms for AI to suggest completions
   - You should see suggestions appear in the autocomplete menu

2. **Accept suggestions with Tab**:
   - Type `git ` 
   - Wait for suggestions
   - Press **Tab** to accept the first suggestion
   - The suggestion should be appended to your input

3. **Test different commands**:
   - `ls `
   - `cd `
   - `docker `
   - `npm `
   - Any command prefix should trigger AI suggestions

4. **Test context awareness**:
   - Run several commands first (they'll be saved to history)
   - Then type a new command - it should use history for context

5. **Exit**:
   - Type `exit` or press `Ctrl+C`

### 5. Test Daemon Mode

Start the daemon:

```bash
./synx daemon
```

In another terminal, test the socket API:

```bash
# Connect to daemon socket
socat UNIX-CONNECT:~/.synx/daemon.sock -

# Send a JSON request:
echo '{"type":"suggest","input":"build "}' | socat UNIX-CONNECT:~/.synx/daemon.sock -

# Or use netcat (if available):
echo '{"type":"suggest","input":"git "}' | nc -U ~/.synx/daemon.sock
```

### 6. Test Shell Completion

Generate completion scripts:

```bash
# For bash
./synx completion bash > synx_bash_completion
source synx_bash_completion

# For zsh
./synx completion zsh > synx_zsh_completion
source synx_zsh_completion

# For fish
./synx completion fish > ~/.config/fish/completions/synx.fish
```

Then test tab completion:
```bash
synx <TAB>  # Should show available commands
synx gen<TAB>  # Should complete to "generate"
```

## Advanced Testing

### Test History Caching

```bash
# Check history file
cat ~/.synx_history

# Should show timestamped commands like:
# 2024-01-15T10:30:00Z|git status
# 2024-01-15T10:30:05Z|synx generate
```

### Test Configuration

```bash
# View current config
./synx config get

# Set config
./synx config set --provider openai --api-key key123 --model gpt-4

# Remove config
./synx config remove
```

### Test Git Hook Integration

```bash
# Initialize git hook
./synx init

# Check hook was created
cat .git/hooks/prepare-commit-msg

# Make a commit (should auto-generate message)
git add .
git commit  # Message should be auto-generated
```

## Troubleshooting

### No suggestions appearing?

1. **Check API key is configured**:
   ```bash
   ./synx config get
   ```

2. **Check API is reachable**:
   ```bash
   curl -I https://api.openrouter.ai  # or your provider's API
   ```

3. **Increase debounce delay** (if suggestions are too slow):
   ```bash
   ./synx suggest --debounce 500
   ```

4. **Check logs** (if errors occur):
   ```bash
   # Errors go to stderr, check terminal output
   ```

### Suggestions not extending input?

- Make sure you type a space or partial word (e.g., `build ` not just `build`)
- The AI needs context - try typing more (e.g., `git add ` instead of `git `)

### Tab not working?

- Ensure you're using the `synx suggest` command (not just shell completion)
- Tab completion only works in interactive mode
- Check that a suggestion is available (should appear in autocomplete menu)

## Automated Testing

Run unit tests:

```bash
go test ./...
```

Run with coverage:

```bash
make test-coverage
```

## Performance Testing

Test debounce behavior:

```bash
# Fast typing (should debounce)
./synx suggest --debounce 100

# Slower, more careful suggestions
./synx suggest --debounce 1000
```

Test with different max suggestions:

```bash
# Show more suggestions
./synx suggest --max-suggestions 10
```

