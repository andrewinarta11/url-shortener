package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"url-shortener/modules/link/repository/memory"
	"url-shortener/modules/link/service"
)

type handlerTestClock struct{}

func (handlerTestClock) Now() time.Time {
	return time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
}

type handlerTestGenerator struct{}

func (handlerTestGenerator) Generate() (string, error) {
	return "AbCd2345", nil
}

func newTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)

	storage := memory.NewStorage()

	linkService := service.NewWithGenerator(
		storage,
		handlerTestClock{},
		"https://sho.rt",
		handlerTestGenerator{},
	)

	h := New(linkService, "https://sho.rt")

	router := gin.New()
	h.RegisterRoutes(router)

	return router
}

func TestCreateLink_Success(t *testing.T) {
	router := newTestRouter()

	body := `{"long_url":"https://example.com"}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/links",
		strings.NewReader(body),
	)
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d: %s",
			http.StatusCreated, rec.Code, rec.Body.String())
	}

	var response CreateLinkResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response.Code != "AbCd2345" {
		t.Errorf("unexpected code: %s", response.Code)
	}

	if response.ShortURL != "https://sho.rt/s/AbCd2345" {
		t.Errorf("unexpected short URL: %s", response.ShortURL)
	}

	if response.LongURL != "https://example.com" {
		t.Errorf("unexpected long URL: %s", response.LongURL)
	}

	if response.ExpiresAt.Sub(response.CreatedAt) != 24*time.Hour {
		t.Errorf("expected default TTL of 24 hours")
	}
}

func TestCreateLink_InvalidRequest(t *testing.T) {
	router := newTestRouter()

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/links",
		strings.NewReader(`{"unknown_field":"value"}`),
	)
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d",
			http.StatusBadRequest, rec.Code)
	}

	var response map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}

	if _, ok := response["error"]; !ok {
		t.Error("expected error object in response")
	}
}

func TestRedirectLink_Success(t *testing.T) {
	router := newTestRouter()

	createReq := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/links",
		strings.NewReader(`{"long_url":"https://example.com"}`),
	)
	createReq.Header.Set("Content-Type", "application/json")

	createRec := httptest.NewRecorder()
	router.ServeHTTP(createRec, createReq)

	if createRec.Code != http.StatusCreated {
		t.Fatalf("failed to create test link: %s", createRec.Body.String())
	}

	req := httptest.NewRequest(
		http.MethodGet,
		"/s/AbCd2345",
		nil,
	)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusFound {
		t.Fatalf("expected status %d, got %d",
			http.StatusFound, rec.Code)
	}

	if location := rec.Header().Get("Location"); location != "https://example.com" {
		t.Errorf("unexpected redirect location: %s", location)
	}
}

func TestGetStats_Success(t *testing.T) {
	router := newTestRouter()

	createReq := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/links",
		strings.NewReader(`{"long_url":"https://example.com"}`),
	)
	createReq.Header.Set("Content-Type", "application/json")

	createRec := httptest.NewRecorder()
	router.ServeHTTP(createRec, createReq)

	if createRec.Code != http.StatusCreated {
		t.Fatalf("failed to create test link: %s", createRec.Body.String())
	}

	redirectReq := httptest.NewRequest(
		http.MethodGet,
		"/s/AbCd2345",
		nil,
	)
	redirectRec := httptest.NewRecorder()
	router.ServeHTTP(redirectRec, redirectReq)

	if redirectRec.Code != http.StatusFound {
		t.Fatalf("failed to redirect test link")
	}

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/stats/AbCd2345",
		nil,
	)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d",
			http.StatusOK, rec.Code)
	}

	var response LinkStatsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response.Code != "AbCd2345" {
		t.Errorf("unexpected code: %s", response.Code)
	}

	if response.ClickCount != 1 {
		t.Errorf("expected click count 1, got %d", response.ClickCount)
	}

	if response.LastAccessedAt == nil {
		t.Error("expected last_accessed_at to be set")
	}
}

func TestRedirectLink_NotFound(t *testing.T) {
	router := newTestRouter()

	req := httptest.NewRequest(
		http.MethodGet,
		"/s/Unknown1",
		nil,
	)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d",
			http.StatusNotFound, rec.Code)
	}
}
