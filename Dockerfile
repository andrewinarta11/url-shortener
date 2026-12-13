
# Build stage
FROM golang:1.26.5-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build \
    -o url-shortener \
    ./cmd/api

# Runtime stage
FROM alpine:3.22

WORKDIR /app

RUN addgroup -S appgroup && \
    adduser -S appuser -G appgroup

COPY --from=builder /app/url-shortener .

USER appuser

EXPOSE 8080

ENTRYPOINT ["./url-shortener"]
