# Pack Calculator

A Go application that calculates the optimal number of packs needed to fulfill customer orders, following specific business rules to minimize items shipped while using the fewest possible packs.

## Problem Statement

The application handles orders for products that ship in various pack sizes:
- Default pack sizes: 250, 500, 1000, 2000, 5000 items
- Pack sizes are configurable and can be changed without code modifications

### Business Rules

1. **Only whole packs can be sent** - Packs cannot be broken open
2. **Minimize total items** - Send the least amount of items to fulfill the order
3. **Minimize pack count** - Within the constraints of rules 1 & 2, send as few packs as possible

*Note: Rule #2 takes precedence over rule #3*

### Example Calculations

| Items Ordered | Correct Packs | Incorrect Examples |
|---------------|---------------|-------------------|
| 1 | 1 x 250 | 1 x 500 (more items) |
| 250 | 1 x 250 | 1 x 500 (more items) |
| 251 | 1 x 500 | 2 x 250 (more packs) |
| 501 | 1 x 500, 1 x 250 | 1 x 1000 (more items) |
| 12001 | 2 x 5000, 1 x 2000, 1 x 250 | 3 x 5000 (more items) |

## Features

- **HTTP API** with multiple endpoints for pack calculation and configuration
- **Web UI** for easy interaction with the API
- **Flexible pack sizes** - Configure pack sizes without code changes
- **Comprehensive testing** including edge cases
- **Docker support** for easy deployment
- **Health check endpoint** for monitoring

## Project Structure

```
pack-calculator/
├── cmd/server/          # Application entry point
│   └── main.go
├── internal/
│   ├── calculator/      # Core calculation logic
│   │   ├── calculator.go
│   │   ├── algorithm.go
│   │   └── calculator_test.go
│   ├── handlers/        # HTTP request handlers
│   │   ├── handlers.go
│   │   └── handlers_test.go
│   └── models/          # Data structures
│       └── pack.go
├── static/              # Web UI files
│   ├── index.html
│   ├── style.css
│   └── script.js
├── Dockerfile
├── docker-compose.yml
├── magefile.go          # Build automation
├── go.mod
└── README.md
```

## Quick Start

### Prerequisites

- Go 1.24 or higher
- Mage (install with: `go install github.com/magefile/mage@latest`)
- Docker (optional, for containerized deployment)

### Running Locally

1. **Clone and navigate to the project:**
   ```bash
   cd pack-calculator
   ```

2. **Install dependencies:**
   ```bash
   go mod download
   ```

3. **Run the application:**
   ```bash
   mage run
   ```

   Or directly with Go:
   ```bash
   go run cmd/server/main.go
   ```

4. **Access the application:**
   - Web UI: http://localhost:8080
   - Health check: http://localhost:8080/health

### Running with Docker

1. **Build and run with Docker Compose:**
   ```bash
   docker-compose up --build
   ```

2. **Or build and run manually:**
   ```bash
   docker build -t pack-calculator .
   docker run -p 8080:8080 pack-calculator
   ```

## API Documentation

### Base URL
```
http://localhost:8080
```

### Endpoints

#### 1. Calculate Packs (POST)
```
POST /api/calculate
Content-Type: application/json

{
  "order_quantity": 1250
}
```

**Response:**
```json
{
  "order_quantity": 1250,
  "total_items": 1250,
  "total_packs": 2,
  "packs": [
    {
      "pack_size": 1000,
      "quantity": 1
    },
    {
      "pack_size": 250,
      "quantity": 1
    }
  ]
}
```

#### 2. Calculate Packs (GET with Query)
```
GET /api/calculate/query?quantity=1250
```

Same response format as POST endpoint.

#### 3. Get Pack Sizes
```
GET /api/pack-sizes
```

**Response:**
```json
{
  "pack_sizes": [5000, 2000, 1000, 500, 250]
}
```

#### 4. Update Pack Sizes
```
PUT /api/pack-sizes
Content-Type: application/json

{
  "pack_sizes": [100, 200, 500, 1000]
}
```

**Response:**
```json
{
  "pack_sizes": [1000, 500, 200, 100]
}
```

#### 5. Health Check
```
GET /health
```

**Response:**
```json
{
  "status": "healthy"
}
```

### Error Responses

All endpoints return errors in this format:
```json
{
  "error": "Bad Request",
  "message": "Order quantity must be non-negative"
}
```

## Testing

### Using Mage (Recommended)

View all available targets:
```bash
mage -l
```

Common development tasks:
```bash
mage build         # Build the application
mage run           # Run locally
mage test          # Run all tests
mage testVerbose   # Run tests with verbose output
mage coverage      # Generate coverage report
mage fmt           # Format code
mage check         # Format and test
mage clean         # Clean build artifacts
mage dev           # Setup development environment
```

Docker tasks:
```bash
mage docker:build  # Build Docker image
mage docker:run    # Run with Docker Compose
mage docker:clean  # Clean Docker artifacts
```

### Traditional Go Commands

```bash
go test ./... -v                    # Run all tests
go test ./internal/calculator -v    # Run specific package tests
go test ./internal/handlers -v      # Run handler tests
go test ./internal/calculator -bench=.  # Run benchmarks
```

### Edge Case Testing

The application includes a specific test for the edge case mentioned in requirements:
- Pack sizes: 23, 31, 53
- Order quantity: 500,000
- Expected result: {23: 2, 31: 7, 53: 9429}

Run this specific test:
```bash
mage test                    # Run all tests (includes edge case)
# Or specifically:
go test ./internal/calculator -run TestCalculatePacks_EdgeCase -v
```

## Algorithm Details

The pack calculation uses a dynamic programming approach:

1. **Dynamic Programming Phase**: Finds the minimum total items needed to satisfy the order
2. **Backtracking Phase**: Reconstructs which packs were used
3. **Optimization Phase**: Consolidates smaller packs into larger ones when possible without increasing total items

This ensures both business rules are satisfied:
- Minimum items (Rule 2)
- Minimum packs within the constraint of minimum items (Rule 3)

## Configuration

### Environment Variables

- `PORT`: Server port (default: 8080)

### Pack Size Configuration

Pack sizes can be updated at runtime via:
- Web UI interface
- API endpoint (`PUT /api/pack-sizes`)

Pack sizes are automatically sorted in descending order for optimal calculation performance.

## Development

### Code Style
- Follows Go conventions and best practices
- Meaningful variable and function names
- Comprehensive error handling
- Clean separation of concerns

### Project Architecture
- **Hexagonal Architecture**: Clear separation between business logic and external concerns
- **Dependency Injection**: Easy testing and modularity
- **Interface-based Design**: Flexible and testable code

### Adding New Features

1. Add business logic to `internal/calculator/`
2. Add HTTP handlers to `internal/handlers/`
3. Add data models to `internal/models/`
4. Write comprehensive tests (`mage test`)
5. Update API documentation
6. Use `mage check` to ensure code quality

### Build Automation

This project uses **Mage** for build automation:

**Quick Start with Mage:**
```bash
mage dev           # Setup development environment
mage run           # Start the application
mage test          # Run tests
mage docker:run    # Run with Docker
```
