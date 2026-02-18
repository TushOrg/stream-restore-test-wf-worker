# GitHub Copilot Instructions for Workload Factory Worker (wf-worker)

## Project Overview
This is a Go project named "wfworker" built with Go 1.25.1. The project follows standard Go conventions and best practices.

## Code Style Guidelines

### Go Conventions
- Follow standard Go formatting with `gofmt`
- Use meaningful variable and function names
- Write idiomatic Go code following effective Go patterns
- Use proper error handling with explicit error returns
- Follow the Go naming conventions (PascalCase for exported, camelCase for unexported)

### Project Structure
- Keep the main package in the root directory
- Organize code into logical packages as the project grows
- Use standard Go project layout when adding more packages:
  - `cmd/` for application entry points
  - `pkg/` for library code
  - `internal/` for private application code
  - `api/` for API definitions
  - `configs/` for configuration files
  - `scripts/` for build and deployment scripts

### Documentation
- Add package-level documentation for all packages
- Document exported functions, types, and variables
- Use Go doc comments (starting with the name being documented)
- Keep README.md updated with project changes

### Testing
- Write unit tests for all public functions
- Use table-driven tests when appropriate
- Follow the naming convention `TestFunctionName`
- Place tests in `*_test.go` files
- Aim for good test coverage

### Dependencies
- Use Go modules for dependency management
- Keep dependencies minimal and well-justified
- Use standard library when possible
- Pin dependency versions for reproducible builds

### Error Handling
- Always handle errors explicitly
- Use descriptive error messages
- Wrap errors with context when appropriate using `fmt.Errorf`
- Consider using custom error types for different error categories

### Performance Considerations
- Use appropriate data structures for the use case
- Consider memory allocation patterns
- Use buffered I/O when working with files
- Profile code when performance is critical

### Security
- Validate all inputs
- Use secure coding practices
- Keep dependencies updated
- Follow Go security best practices

## AI Assistant Guidelines
When suggesting code changes:
1. Ensure all suggestions compile and follow Go best practices
2. Include proper error handling in all code suggestions
3. Suggest adding tests for new functionality
4. Consider performance implications of suggested changes
5. Maintain consistency with existing code style
6. Suggest improvements for code readability and maintainability
7. No need to summarize the changes you made; just provide the updated code.

## Common Patterns to Follow
- Use contexts for cancellation and timeouts
- Implement proper logging with structured logging libraries
- Use interfaces for better testability and modularity
- Follow the principle of least privilege
- Implement graceful shutdown for long-running services