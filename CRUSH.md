# CRUSH.md - Project Configuration

## Build/Lint/Test Commands
- **Build**: Don't build a binary. Run or test instead.
- **Run**: `go run main.go` or `go run .`
- **Lint**: `golangci-lint run` or `go vet ./...`
- **Test**: `go test ./...` or `go test -v ./...`
- **Single test**: `go test -run TestName` or `go test -v ./pkg -run TestName`
- **Type check**: (Go has built-in type checking)
- **Format**: `go fmt ./...` or `gofmt -w .`
- **Tidy**: `go mod tidy`

## Code Style Guidelines
- **Imports**: Group standard library, third-party, local. Use `goimports` for automatic sorting.
- **Formatting**: Use `go fmt`. Tabs for indentation, no line limit enforced by Go.
- **Naming**: camelCase for unexported, PascalCase for exported, ALL_CAPS for constants.
- **Types**: Use Go's type system. Prefer interfaces for abstractions.
- **Error handling**: Always handle errors explicitly. Return errors as last value.
- **Functions**: Keep functions focused, prefer composition over inheritance.
- **Comments**: Use godoc format. Comment all exported functions, types, and packages.
- **Testing**: Use table-driven tests, `_test.go` suffix, descriptive test names with `Test` prefix.
- **Go Features**: Never name the empty interface `interface{}`. Always name it `any`.