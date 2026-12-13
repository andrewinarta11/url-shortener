# URL Shortener Service Specification

**Version:** 1.0.0  
**Status:** Draft  
**Language:** Go  
**Development Approach:** Spec-Driven Development

---

## 1. Purpose and Scope

The URL Shortener Service provides an HTTP API that converts long URLs into short, human-readable URLs. Users can access the short URL to be redirected to the original destination and retrieve basic usage statistics, including click counts.

The initial implementation targets a single service instance using in-memory storage, with an architecture that allows the storage engine to be replaced by a managed database without modifying business logic.

### 1.1 In Scope

- Create short URLs with configurable expiration.
- Generate unique, human-readable short codes.
- Redirect users to active original URLs.
- Track click counts and last access timestamps.
- Retrieve URL statistics.
- Enforce URL validation and expiration rules.
- Protect user privacy by avoiding IP address and PII persistence.
- Provide storage abstraction and concurrency-safe operations.

### 1.2 Out of Scope

- User registration and authentication.
- Custom short-code aliases.
- Editing or deleting existing links through the API.
- QR code generation.
- Advanced analytics, geographic tracking, and device tracking.
- Rate limiting and abuse detection.
- Real database integration.
- Distributed deployment and cloud infrastructure.
- Web-based user interface.

---

## 2. Assumptions and Open Questions

The original product brief does not define several implementation details. The following assumptions establish deterministic behavior for the initial implementation.

| Topic | Assumption | Open Question |
|---|---|---|
| Default TTL | 86,400 seconds (24 hours). | Should the default expiration be configurable? |
| TTL boundaries | Minimum 60 seconds; maximum 2,592,000 seconds (30 days). | Should the product allow permanent links? |
| Expiration behavior | Expiration is fixed at creation and is not extended by clicks. | Should frequently accessed links remain active? |
| Duplicate URLs | Every creation generates an independent short code, even for identical URLs. | Should identical URLs reuse existing codes? |
| URL schemes | Only HTTP and HTTPS are accepted. | Should additional schemes be supported? |
| URL length | Maximum 2,048 bytes. | Should this limit be configurable? |
| Short-code format | Eight characters using a restricted alphanumeric alphabet. | Should code length be configurable? |
| Code collision | Retry generation up to five times before returning an internal error. | Is a different retry limit preferred? |
| Expired statistics | Statistics remain available for expired links while their records are retained. | How long should expired records remain accessible? |
| Cleanup | Background cleanup removes records 30 days after expiration. | Should cleanup retention be configurable? |
| Click counting | Only successful redirects count as clicks. | Should bots or automated requests be excluded? |
| Storage | In-memory storage for the assignment. | Which managed database should be used in production? |

---

## 3. Functional Requirements

### 3.1 Create Short URL

**FR-1 — Request validation**

WHEN a client submits a create request without `long_url`, THE SYSTEM SHALL return HTTP 400.

**FR-2 — URL validation**

WHEN a client submits a URL that is not a valid absolute HTTP or HTTPS URL, THE SYSTEM SHALL return HTTP 400.

**FR-3 — URL length**

WHEN a client submits a URL exceeding 2,048 bytes, THE SYSTEM SHALL return HTTP 400.

**FR-4 — Default expiration**

WHEN a client creates a link without specifying `ttl_seconds`, THE SYSTEM SHALL assign an expiration of 86,400 seconds from its creation time.

**FR-5 — TTL boundaries**

WHEN a client specifies `ttl_seconds` below 60 or above 2,592,000, THE SYSTEM SHALL return HTTP 400.

**FR-6 — Link creation response**

WHEN a valid create request is submitted, THE SYSTEM SHALL return HTTP 201 containing:
- `code`
- `short_url`
- `long_url`
- `created_at`
- `expires_at`

### 3.2 Short-Code Generation

**FR-7 — Code format**

THE SYSTEM SHALL generate short codes containing exactly eight characters using this alphabet:

`23456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz`

The alphabet SHALL exclude `0`, `O`, `I`, `l`, and `1`.

**FR-8 — Code uniqueness**

THE SYSTEM SHALL ensure that a generated code does not already exist in storage before creating a link.

**FR-9 — Collision handling**

WHEN a generated code collides with an existing code, THE SYSTEM SHALL retry generation up to five times. If all attempts collide, THE SYSTEM SHALL return HTTP 500 without overwriting existing records.

**FR-10 — Randomness**

THE SYSTEM SHALL use Go's `crypto/rand` for short-code generation.

**FR-11 — Independent links**

WHEN the same `long_url` is submitted multiple times, THE SYSTEM SHALL create independent records with different codes.

### 3.3 Redirect

**FR-12 — Successful redirect**

WHEN a client requests `GET /s/{code}` for an active code, THE SYSTEM SHALL return HTTP 302 with the original URL in the `Location` header.

**FR-13 — Click tracking**

WHEN a successful redirect occurs, THE SYSTEM SHALL increment `click_count` exactly once and update `last_accessed_at`.

**FR-14 — Unknown code**

WHEN a requested code does not exist, THE SYSTEM SHALL return HTTP 404.

**FR-15 — Expired code**

WHEN a requested code has reached or passed its expiration time, THE SYSTEM SHALL return HTTP 404 and SHALL NOT increment its click count.

### 3.4 Statistics

**FR-16 — Retrieve statistics**

WHEN a client requests `GET /api/v1/stats/{code}` for an existing retained record, THE SYSTEM SHALL return HTTP 200 containing:
- `long_url`
- `created_at`
- `expires_at`
- `click_count`
- `last_accessed_at`

**FR-17 — Unknown statistics**

WHEN a requested code does not exist or its record has been purged, THE SYSTEM SHALL return HTTP 404.

**FR-18 — Expired statistics**

THE SYSTEM SHALL allow statistics retrieval for expired records that have not yet been purged.

**FR-19 — Last access**

THE SYSTEM SHALL return `last_accessed_at` as `null` when the link has never been successfully accessed.

### 3.5 Expiration and Cleanup

**FR-20 — Expiration definition**

A link SHALL be considered expired when `current_time >= expires_at`.

**FR-21 — Fixed expiration**

THE SYSTEM SHALL NOT extend `expires_at` when a link is accessed.

**FR-22 — Background cleanup**

THE SYSTEM SHALL periodically remove records whose expiration time is more than 30 days in the past.

**FR-23 — Cleanup safety**

Cleanup SHALL NOT remove active records or records that are still within their 30-day post-expiration retention period.

---

## 4. Non-Functional Requirements

**NFR-1 — Privacy**

THE SYSTEM SHALL NOT persist or log requester IP addresses, user agents, cookies, authorization headers, or other personally identifiable information.

Allowed application logs:
- Request method.
- Request path, excluding query parameters.
- HTTP response status.
- Processing duration.
- Internal error category.

Original URLs SHALL NOT be written to application logs.

**NFR-2 — Processing-time observability**

EVERY HTTP response, including successful requests, redirects, and errors, SHALL contain:

`X-Processing-Time-Micros`

The value SHALL represent elapsed server-side processing time in microseconds, measured from request handling start until the response is ready to be written. It SHALL be a non-negative integer.

**NFR-3 — Concurrency correctness**

THE SYSTEM SHALL guarantee that concurrent successful redirects do not lose click-count increments.

A test with at least 100 concurrent redirects to the same active link SHALL produce an exact click count equal to the number of successful redirects.

**NFR-4 — Performance target**

For the initial single-instance in-memory implementation:

- Target: 100 requests per second under a controlled benchmark.
- Target latency: p95 below 100 ms.
- Benchmark duration: at least 60 seconds.
- No lost click increments during the benchmark.

These are initial engineering targets, not claims of production capacity. They provide a measurable baseline for the assignment.

**NFR-5 — Storage abstraction**

Business logic SHALL depend only on a storage interface. The concrete storage implementation SHALL be injected through dependency initialization.

Replacing in-memory storage with a database SHALL NOT require changes to business logic.

**NFR-6 — Deterministic expiration testing**

Expiration tests SHALL use an injected clock or mocked time provider. Tests SHALL NOT depend on `time.Sleep` or real-time waiting.

**NFR-7 — Code quality**

The CI pipeline SHALL enforce:

- Go linting through `golangci-lint`.
- `gocyclo` maximum cyclomatic complexity of 10 per function.
- `revive` lint checks.
- Automated tests.
- Requirement-to-test traceability verification.

Any lint warning or failed quality gate SHALL fail the pipeline.

**NFR-8 — Container security**

The service SHALL be packaged using a multi-stage Dockerfile and run as a non-root user.

---

## 5. Interface Contracts

### 5.1 HTTP API

Base path: `/api/v1`

| Method | Endpoint | Success | Description |
|---|---|---|---|
| POST | `/links` | 201 | Create a short URL |
| GET | `/s/{code}` | 302 | Redirect to original URL |
| GET | `/stats/{code}` | 200 | Retrieve link statistics |

All endpoints SHALL include `X-Processing-Time-Micros`.

#### Create Request

`POST /api/v1/links`

```json
{
  "long_url": "https://example.com/article",
  "ttl_seconds": 3600
}
```

`ttl_seconds` is optional.

#### Create Response — 201

```json
{
  "code": "Abc234XY",
  "short_url": "http://localhost:8080/s/Abc234XY",
  "long_url": "https://example.com/article",
  "created_at": "2026-12-13T10:00:00Z",
  "expires_at": "2026-12-13T11:00:00Z"
}
```

#### Statistics Response — 200

```json
{
  "long_url": "https://example.com/article",
  "created_at": "2026-12-13T10:00:00Z",
  "expires_at": "2026-12-13T11:00:00Z",
  "click_count": 10,
  "last_accessed_at": "2026-12-13T10:30:00Z"
}
```

#### Error Response

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Invalid URL"
  }
}
```

Standard status codes:

| Status | Meaning |
|---|---|
| 400 | Invalid request or validation failure |
| 404 | Unknown or expired redirect code; unknown or purged stats record |
| 405 | Unsupported HTTP method |
| 500 | Internal server or code-generation failure |

### 5.2 Storage Interface

The business layer SHALL depend on the following logical operations:

| Operation | Responsibility | Atomicity |
|---|---|---|
| `Create` | Insert a new short-link record | Code uniqueness and insertion are atomic |
| `Get` | Retrieve a record by code | Consistent record retrieval |
| `Redirect` | Validate expiration and update click statistics | Expiration check, increment, and last-access update are atomic |
| `GetStats` | Retrieve link statistics, including retained expired records | Consistent snapshot |
| `DeleteExpired` | Remove records beyond retention | Safe concurrent deletion |

Storage errors SHALL distinguish at least:
- Record not found.
- Code already exists.
- Internal storage failure.

The redirect operation SHALL return an explicit result distinguishing active, expired, and unknown records.

The in-memory implementation SHALL use synchronization to preserve these guarantees.

---

## 6. Traceability Matrix

| Requirement | Verification |
|---|---|
| FR-1 to FR-3 | `TestCreateValidation` |
| FR-4 to FR-5 | `TestCreateTTL` |
| FR-6 | `TestCreateResponse` |
| FR-7 | `TestCodeFormat` |
| FR-8 to FR-9 | `TestCodeCollision` |
| FR-10 | Code review / implementation inspection |
| FR-11 | `TestDuplicateURLCreatesDifferentCodes` |
| FR-12 | `TestRedirectActiveLink` |
| FR-13 | `TestConcurrentRedirects` |
| FR-14 to FR-15 | `TestRedirectUnknownOrExpired` |
| FR-16 to FR-19 | `TestGetStats` |
| FR-20 to FR-21 | `TestExpirationBoundary` |
| FR-22 to FR-23 | `TestDeleteExpired` |
| NFR-1 | `TestPrivacyNoPII` |
| NFR-2 | `TestProcessingTimeHeader` |
| NFR-3 | `TestConcurrentRedirects` |
| NFR-4 | Benchmark tests |
| NFR-5 | `TestServiceWithStorageInterface` |
| NFR-6 | Deterministic clock tests |
| NFR-7 | GitHub Actions quality gates |
| NFR-8 | Dockerfile inspection and container smoke test |

---

## 7. Spec Change Log

| Version | Date | Change |
|---|---|---|
| 1.0.0 | 2026-12-13 | Initial specification based on the take-home assignment and agreed assumptions. |

**Change policy:** Any requirement or contract change during implementation MUST be recorded here with its reason. Tests and implementation MUST be updated to reflect the approved specification change.

---

**End of Specification**