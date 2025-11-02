# CommitAI Examples

This document provides practical examples of using CommitAI.

## Basic Usage

### 1. Initial Setup

```bash
# Install CommitAI (after building)
make install

# Initialize in your git repository
cd /path/to/your/repo
commitai init
```

### 2. Configure API Key

```bash
# Set configuration
commitai config set \
  --provider openai \
  --api-key sk-... \
  --model gpt-4
```

### 3. Generate Commit Message

```bash
# Stage your changes
git add .

# Generate commit message
commitai generate
```

Example output:
```
feat(api): add user authentication endpoint

Implement JWT-based authentication with token refresh mechanism.
Adds secure login/logout endpoints and middleware for protected routes.
```

### 4. Automatic Generation via Git Hook

After running `commitai init`, commit messages are automatically generated:

```bash
# Stage changes
git add .

# Commit without -m flag (message will be auto-generated)
git commit
```

The hook will:
1. Detect staged changes
2. Generate commit message using AI
3. Insert it into the commit message file
4. Open your editor for review/edit

## Configuration Examples

### Using Environment Variables

```bash
# Override stored config with environment variables
export COMMITAI_PROVIDER=anthropic
export COMMITAI_API_KEY=sk-ant-...
export COMMITAI_MODEL=claude-3-opus-20240229

# Generate with environment config
commitai generate
```

### Different Providers

**OpenAI:**
```bash
commitai config set \
  --provider openai \
  --api-key sk-... \
  --model gpt-4-turbo-preview
```

**Anthropic:**
```bash
commitai config set \
  --provider anthropic \
  --api-key sk-ant-... \
  --model claude-3-opus-20240229
```

**OpenRouter:**
```bash
commitai config set \
  --provider openrouter \
  --api-key sk-or-... \
  --model openai/gpt-4
```

### View Current Configuration

```bash
commitai config get
```

Output:
```
Current Configuration:
  Provider: openai
  Model: gpt-4
  API Key: sk-...abcd
```

### Remove Configuration

```bash
commitai remove
```

## Workflow Examples

### Example 1: Feature Development

```bash
# Work on a new feature
git checkout -b feature/user-auth
# ... make changes ...
git add src/auth.go src/middleware.go

# Generate commit message
commitai generate

# Output:
# feat(auth): implement user authentication system
# 
# Add JWT-based authentication with refresh tokens.
# Includes middleware for route protection and user session management.

# Review and commit
git commit -F <(commitai generate)
```

### Example 2: Bug Fix

```bash
# Fix a bug
git add src/bugfix.go

# Generate commit message
commitai generate

# Output:
# fix(api): resolve null pointer exception in user endpoint
# 
# Add null checks before accessing user object properties.
# Prevents crashes when user data is incomplete.
```

### Example 3: Documentation Update

```bash
git add README.md docs/

commitai generate

# Output:
# docs: update API documentation and usage examples
# 
# Expand README with authentication examples.
# Add troubleshooting section to documentation.
```

## Advanced Usage

### Custom Model Selection

```bash
# Use a faster/cheaper model for quick commits
COMMITAI_MODEL=gpt-3.5-turbo commitai generate

# Use a more capable model for complex changes
COMMITAI_MODEL=gpt-4 commitai generate
```

### CI/CD Integration

In CI pipelines, use environment variables:

```yaml
# .github/workflows/ci.yml
- name: Generate commit message
  env:
    COMMITAI_PROVIDER: openai
    COMMITAI_API_KEY: ${{ secrets.OPENAI_API_KEY }}
    COMMITAI_MODEL: gpt-3.5-turbo
  run: |
    commitai generate > commit_msg.txt
    # Use commit_msg.txt in your workflow
```

### Integration with Other Tools

**With pre-commit:**
```yaml
# .pre-commit-config.yaml
repos:
  - repo: local
    hooks:
      - id: commitai
        name: Generate commit message
        entry: commitai generate
        language: system
        pass_filenames: false
```

**With custom script:**
```bash
#!/bin/bash
# scripts/commit-with-ai.sh

git add .
MSG=$(commitai generate)
echo "Generated: $MSG"
read -p "Use this message? (y/n) " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
  git commit -m "$MSG"
else
  echo "Aborted. Edit message and commit manually."
fi
```

## Troubleshooting

### Hook Not Executing

```bash
# Check if hook exists
ls -la .git/hooks/prepare-commit-msg

# Verify hook is executable
chmod +x .git/hooks/prepare-commit-msg

# Test hook manually
.git/hooks/prepare-commit-msg .git/COMMIT_EDITMSG message

# Reinstall hook
commitai init
```

### API Errors

```bash
# Check configuration
commitai config get

# Test with verbose logging (set log level)
export ZEROLOG_LOG_LEVEL=debug
commitai generate

# Verify API key
curl https://api.openai.com/v1/models \
  -H "Authorization: Bearer $COMMITAI_API_KEY"
```

### No Staged Changes

```bash
# Ensure files are staged
git status
git add .

# Generate message
commitai generate
```

## Best Practices

1. **Review Generated Messages**: Always review AI-generated messages before committing
2. **Edit When Needed**: Modify messages to match your team's conventions
3. **Use Appropriate Models**: Use faster models for simple changes, better models for complex ones
4. **Environment Variables for CI**: Never hardcode API keys in scripts
5. **Regular Updates**: Keep CommitAI updated for latest features and bug fixes

## Tips

- Use `git commit --amend` to modify an auto-generated message
- Combine with `git add -p` for partial staging and more focused messages
- For teams, share a common configuration guide
- Consider model costs when choosing between options
