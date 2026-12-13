# URL Shortener

A lightweight URL shortening API built with Go and Gin. Supports short-link creation, redirection, expiration, and click statistics.

## Requirements

- Go 1.26.5 or later
- Git
- Docker (optional)

## Getting Started

Clone the repository and install dependencies:

```bash
git clone <repository-url>
cd url-shortener
go mod download
```

Create a `.env` file:

```env
PORT=8080
BASE_URL=http://localhost:8080
```

Run the application:

```bash
go run ./cmd/api
```

The API is available at `http://localhost:8080`.

## Docker

Build and run:

```bash
docker build -t url-shortener:latest .

docker run -d \
  --name url-shortener \
  -p 8080:8080 \
  --env-file .env \
  url-shortener:latest
```

The Docker image uses a multi-stage build and runs as a non-root user.

## API Documentation

See [`openapi.yaml`](./openapi.yaml) for the complete API contract.

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/v1/links` | Create a short URL |
| GET | `/s/{code}` | Redirect to original URL |
| GET | `/api/v1/stats/{code}` | Retrieve link statistics |

## Testing

```bash
go test ./...
go test -race ./...
go vet ./...
```

## Implementation Notes

- Uses in-memory storage behind a storage interface.
- Links and statistics are lost when the application restarts.
- Storage can be replaced with a persistent database in the future.
- Authentication, advanced analytics, frontend, and production database integration are out of scope.

See [`SPEC.md`](./SPEC.md) for requirements, architecture decisions, capacity planning, scalability considerations, monitoring objectives, and known risks.

## AI Usage

AI tools assisted with requirement analysis, architecture discussions, code review, test planning, and documentation. Final implementation and verification were reviewed by the developer.