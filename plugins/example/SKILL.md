# Example Skill: Code Review

## Overview
This skill helps review code for best practices, potential bugs, and improvements.

## Trigger
Use the `/review` command in the Claude Code CLI.

## Example Usage

```bash
# In Claude Code CLI
> /review main.go

# Or with file path
> /review ./src/utils/helper.go
```

## What it does
1. Reads the specified file
2. Analyzes the code structure
3. Checks for common issues:
   - Code style violations
   - Potential bugs
   - Performance issues
   - Security concerns
   - Best practices
4. Provides actionable suggestions

## Sample Output

```
Reviewing main.go...

✓ Structure: Good
✓ Naming: Clear and descriptive
⚠ Performance: Consider using sync.Pool for allocations on line 45
✗ Security: Potential SQL injection on line 78
  Suggestion: Use parameterized queries

Overall Score: 8/10

Suggestions:
1. Add error handling for file operations
2. Consider adding unit tests for critical functions
3. Document exported functions
```

## Configuration

You can configure the skill in the plugin settings:

```yaml
skills:
  code-review:
    enabled: true
    config:
      max_lines: 500
      check_security: true
      check_performance: true
      check_style: true
```
