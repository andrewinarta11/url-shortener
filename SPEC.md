# URL Shortener — Specification

**Version:** 1.0.0  
**Date:** 2026-12-13  
**Status:** Accepted  
**Language:** Go

## 1. Purpose and Scope

Build a URL shortening service that converts long URLs into short, human-readable links.

The service supports link expiration, HTTP redirects, and basic click statistics. Its architecture must allow the initial in-memory storage to be replaced by a managed database without changing business logic.

**In scope:**
- Create shortened URLs with configurable expiration.
- Generate unique, human-readable short codes.
- Redirect users to original URLs.
- Track successful clicks and last access time.
- Retrieve link statistics.
- Remove expired records after a retention period.
- Provide automated tests, CI, and Docker support.

**Non-goals:**
- User authentication or registration.
- Custom aliases, link editing, or manual deletion.
- Advanced analytics, IP tracking, or device tracking.
- QR code generation, frontend UI, or rate limiting.
- Distributed caching, cloud provisioning, or real database integration.

## 2. Assumptions and Decisions

| ID | Decision | Value |
|---|---|---|
| A-01 | Default TTL | 86,400 seconds (24 hours) |
| A-02 | Allowed TTL | 60–2,592,000 seconds |
| A-03 | Supported URLs | Absolute HTTP/HTTPS only |
| A-04 | Maximum URL length | 2,048 bytes |
| A-05 | Short code | 8 characters |
| A-06 | Code alphabet | `23456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz` |
| A-07 | Code generation | Go `crypto/rand` |
| A-08 | Collision handling | Maximum 5 generated candidates |
| A-09 | Duplicate URLs | Generate independent codes |
| A-10 | Redirect response | HTTP 302 |
| A-11 | Click counting | One increment per successful redirect |
| A-12 | Expiration | `now >= expires_at`; redirects do not extend TTL |
| A-13 | Statistics retention | 30 days after expiration |
| A-14 | Cleanup | Background execution every hour |
| A-15 | Statistics access | Public, without authentication |
| A-16 | Initial storage | In-memory behind a storage interface |
| A-17 | Timestamps | UTC |
| A-18 | Privacy | No client IP, user-agent, or unnecessary PII stored or logged |

Additional rules:
- Omitted TTL uses the default; explicitly supplied TTL must be an integer within the allowed range.
- Expired links return HTTP 404 for redirects but remain accessible through statistics during retention.
- Short codes are not reused while their records exist.
- Code generation exhaustion returns HTTP 500.
- The public short URL base is configurable.

## 3. Functional Requirements

| ID | Requirement | Expected Behavior |
|---|---|---|
| FR-01 | URL validation | Missing, invalid, unsupported-scheme, or overlong URLs return HTTP 400. |
| FR-02 | TTL validation | Apply default TTL or reject values outside the allowed range. |
| FR-03 | Link creation | Return HTTP 201 with code, short URL, original URL, creation time, and expiration time. |
| FR-04 | Code generation | Generate unique 8-character codes using the approved alphabet and secure randomness. |
| FR-05 | Collision handling | Retry up to five candidates; never overwrite existing records. |
| FR-06 | Duplicate URLs | Each creation request produces a new code. |
| FR-07 | Redirect | Active codes return HTTP 302 with the original URL in `Location`. |
| FR-08 | Click tracking | Successful redirects increment clicks exactly once and update last access time. |
| FR-09 | Invalid redirects | Unknown or expired codes return HTTP 404 without incrementing clicks. |
| FR-10 | Statistics | Return link details, click count, and nullable last access time. |
| FR-11 | Expiration | Expiration is checked using the injected current time; redirects never extend TTL. |
| FR-12 | Retention cleanup | Delete records when `now >= expires_at + 30 days`. |

## 4. Non-Functional Requirements

| ID | Requirement | Acceptance Criteria |
|---|---|---|
| NFR-01 | Privacy | No client IP, user-agent, cookies, or original URLs in application access logs or persisted data. Logs may contain method, path without query, status, duration, and internal error category. |
| NFR-02 | Processing time | Every HTTP response includes `X-Processing-Time-Micros`, a non-negative integer measuring server-side request processing time until response writing. |
| NFR-03 | Concurrency | At least 100 simultaneous redirects must produce an exact click count with no lost increments or data races. |
| NFR-04 | Performance | Initial target: 100 requests/second with p95 latency below 100 ms in a controlled benchmark lasting at least 60 seconds. |
| NFR-05 | Storage abstraction | Business logic depends only on the storage interface; implementations must satisfy the same contract. |
| NFR-06 | Testability | Time is injected into business logic; expiration tests must not use sleeps. |
| NFR-07 | Code quality | CI enforces formatting, linting, complexity ≤10, tests, race detection, and traceability. |
| NFR-08 | Container security | Multi-stage Docker build with a non-root runtime user. |

## 5. HTTP API Contract

| Method | Endpoint | Success | Description |
|---|---|---|---|
| POST | `/api/v1/links` | 201 | Create a short URL |
| GET | `/s/{code}` | 302 | Redirect to original URL |
| GET | `/api/v1/stats/{code}` | 200 | Retrieve link statistics |

**Create request:**
```json
{
  "long_url": "https://example.com/article",
  "ttl_seconds": 3600
}
```

**Create response:**
```json
{
  "code": "AbCd2345",
  "short_url": "http://localhost:8080/s/AbCd2345",
  "long_url": "https://example.com/article",
  "created_at": "2026-12-13T10:00:00Z",
  "expires_at": "2026-12-13T11:00:00Z"
}
```

**Statistics response:**
```json
{
  "code": "AbCd2345",
  "long_url": "https://example.com/article",
  "created_at": "2026-12-13T10:00:00Z",
  "expires_at": "2026-12-13T11:00:00Z",
  "click_count": 5,
  "last_accessed_at": "2026-12-13T10:30:00Z"
}
```

Errors use a consistent JSON structure:

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Invalid URL"
  }
}
```

HTTP 400 represents validation errors, 404 represents unavailable links, 405 represents unsupported methods, and 500 represents unexpected internal failures. All responses include the processing-time header.

A separate `openapi.yaml` provides the machine-readable API contract.

## 6. Storage Interface

The application MUST use the following interface:

```go
type Storage interface {
    Create(ctx context.Context, link *Link) error
    Get(ctx context.Context, code string) (*Link, error)
    Redirect(ctx context.Context, code string, now time.Time) (*Link, error)
    GetStats(ctx context.Context, code string) (*Link, error)
    DeleteExpired(ctx context.Context, cutoff time.Time) (int, error)
}
```

The `Link` model contains `Code`, `LongURL`, `CreatedAt`, `ExpiresAt`, `ClickCount`, and `LastAccessedAt`.

Storage operations must be concurrency-safe. `Create` must atomically enforce uniqueness. `Redirect` must atomically check expiration, increment clicks, and update last access time. `GetStats` must allow expired but retained records. `DeleteExpired` removes records whose expiration is at or before the supplied cutoff.

Storage errors include `ErrNotFound`, `ErrCodeAlreadyExists`, `ErrLinkExpired`, and `ErrStorage`.

The initial implementation uses in-memory storage. Future managed database implementations must pass the same storage contract tests.

## 7. Traceability Matrix

Each requirement must have an automated test or explicit verification mapping. The following are planned test mappings, not claims of completed tests.

| Requirement | Test Mapping |
|---|---|
| FR-01–FR-03 | `TestCreateLink_Validation`, `TestCreateLink_Success` |
| FR-04–FR-06 | `TestCodeGenerator_ValidFormat`, `TestCreateLink_CodeCollisionRetries`, `TestCreateLink_DuplicateURLCreatesNewCode` |
| FR-07–FR-09 | `TestRedirectLink_Success`, `TestRedirectLink_NotFound`, `TestMemoryStorage_Redirect_Expired` |
| FR-10 | `TestGetStats_Success`, `TestGetStats_ExpiredLinkStillAvailable` |
| FR-11–FR-12 | `TestRedirectLink_ExpirationBoundary`, `TestMemoryStorage_DeleteExpired_RetentionPeriod` |
| NFR-01 | `TestPrivacy_NoClientIPOrPIIInStorageAndLogs` |
| NFR-02 | `TestProcessingTimeHeader_AllResponses` |
| NFR-03 | `TestMemoryStorage_Redirect_ConcurrentClicks` |
| NFR-04 | `BenchmarkRedirectLink` |
| NFR-05 | `TestStorageContract_*` |
| NFR-06 | `TestRedirectLink_ExpirationBoundary` |
| NFR-07 | CI checks and `check-traceability.go` |
| NFR-08 | Docker build and non-root runtime verification |

The concurrency test must launch at least 100 goroutines redirecting the same code and verify that the final click count equals the successful redirect count. All tests must also pass `go test -race ./...`.

## 8. Acceptance and Change Control

The initial implementation is accepted when all API behaviors, functional requirements, storage contracts, privacy checks, concurrency tests, and CI quality gates pass.

Changes to accepted requirements must update this specification, traceability mappings, and affected tests.

**Change Log**

| Version | Date | Description |
|---|---|---|
| 1.0.0 | 2026-12-13 | Initial specification and scope freeze. |