# URL Shortener

A simple URL shortening API built with Go and Gin.

## Requirements

- **Go 1.26.5 or later**
- Git

## Getting Started

### 1. Clone the Repository

```bash
git clone <repository-url>
cd url-shortener
```

### 2. Install Dependencies

```bash
go mod download
```

### 3. Configure Environment Variables

The application supports the following environment variables:

| Variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | HTTP server port |
| `BASE_URL` | `http://localhost:8080` | Base URL used to generate shortened URLs |

You can configure these variables in your environment or create a `.env` file if your application loads one.

Example:

```env
PORT=8080
BASE_URL=http://localhost:8080
```

### 4. Run the Application

```bash
go run ./cmd/api
```

The API will be available at:

```text
http://localhost:8080
```

## API Documentation

The OpenAPI specification is available in [`openapi.yaml`](./openapi.yaml).

You can import this file into [Postman](https://www.postman.com/) to generate API requests and test the endpoints.

## Running Tests

Run all tests:

```bash
go test ./...
```

Run tests with race detection:

```bash
go test -race ./...
```

Run static analysis:

```bash
go vet ./...
```

## Notes

- The application currently uses in-memory storage.
- All stored links and statistics are lost when the application restarts.
- The storage layer is designed behind an interface to support future database integration.
