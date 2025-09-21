//go:build mage

package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/magefile/mage/mg"
	"github.com/magefile/mage/sh"
)

// Default target to show help
var Default = Help

// Help displays available mage targets
func Help() {
	fmt.Println("Available mage targets:")
	fmt.Println("  build         - Build the application")
	fmt.Println("  run           - Run the application locally")
	fmt.Println("  test          - Run all tests")
	fmt.Println("  testVerbose   - Run tests with verbose output")
	fmt.Println("  coverage      - Run tests with coverage report")
	fmt.Println("  clean         - Clean build artifacts")
	fmt.Println("  deps          - Install and tidy dependencies")
	fmt.Println("  fmt           - Format Go code")
	fmt.Println("  lint          - Run code linting (requires golangci-lint)")
	fmt.Println("  check         - Run format and tests")
	fmt.Println("  docker:build  - Build Docker image")
	fmt.Println("  docker:run    - Run with Docker Compose")
	fmt.Println("  docker:clean  - Clean Docker images and containers")
}

// Build builds the application
func Build() error {
	fmt.Println("Building pack-calculator...")
	if err := os.MkdirAll("bin", 0755); err != nil {
		return err
	}
	return sh.Run("go", "build", "-o", filepath.Join("bin", "pack-calculator"), "./cmd/server")
}

// Run starts the application locally
func Run() error {
	fmt.Println("Starting pack-calculator on port 8080...")
	return sh.Run("go", "run", "./cmd/server/main.go")
}

// Test runs all tests
func Test() error {
	fmt.Println("Running tests...")
	return sh.Run("go", "test", "./...")
}

// TestVerbose runs tests with verbose output
func TestVerbose() error {
	fmt.Println("Running tests with verbose output...")
	return sh.Run("go", "test", "./...", "-v")
}

// Coverage runs tests with coverage report
func Coverage() error {
	fmt.Println("Running tests with coverage...")
	if err := sh.Run("go", "test", "./...", "-coverprofile=coverage.out"); err != nil {
		return err
	}
	if err := sh.Run("go", "tool", "cover", "-html=coverage.out", "-o=coverage.html"); err != nil {
		return err
	}
	fmt.Println("Coverage report generated: coverage.html")
	return nil
}

// Clean removes build artifacts
func Clean() error {
	fmt.Println("Cleaning build artifacts...")
	os.RemoveAll("bin")
	os.Remove("coverage.out")
	os.Remove("coverage.html")
	return nil
}

// Deps installs and tidies dependencies
func Deps() error {
	fmt.Println("Installing dependencies...")
	if err := sh.Run("go", "mod", "download"); err != nil {
		return err
	}
	return sh.Run("go", "mod", "tidy")
}

// Fmt formats Go code
func Fmt() error {
	fmt.Println("Formatting code...")
	return sh.Run("go", "fmt", "./...")
}

// Lint runs code linting (requires golangci-lint)
func Lint() error {
	fmt.Println("Running linter...")
	return sh.Run("golangci-lint", "run")
}

// Check runs format and tests
func Check() error {
	mg.Deps(Fmt)
	return Test()
}

// Docker namespace for docker-related tasks
type Docker mg.Namespace

// Build builds the Docker image
func (Docker) Build() error {
	fmt.Println("Building Docker image...")
	return sh.Run("docker", "build", "-t", "pack-calculator", ".")
}

// Run runs with Docker Compose
func (Docker) Run() error {
	fmt.Println("Running with Docker Compose...")
	return sh.Run("docker-compose", "up", "--build")
}

// Clean removes Docker images and containers
func (Docker) Clean() error {
	fmt.Println("Cleaning Docker images and containers...")
	return sh.Run("docker-compose", "down", "--rmi", "all", "--volumes", "--remove-orphans")
}

// CI runs all checks suitable for continuous integration
func CI() error {
	fmt.Println("Running CI checks...")
	mg.Deps(Fmt, Test, Build)
	return nil
}

// Dev sets up the development environment
func Dev() error {
	fmt.Println("Setting up development environment...")
	mg.Deps(Deps, Build)
	fmt.Println("Development environment ready!")
	fmt.Println("Run 'mage run' to start the application")
	return nil
}