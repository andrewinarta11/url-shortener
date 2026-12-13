package middleware

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestProcessingTime_HeaderExists(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name   string
		status int
	}{
		{name: "success", status: http.StatusOK},
		{name: "created", status: http.StatusCreated},
		{name: "redirect", status: http.StatusFound},
		{name: "not found", status: http.StatusNotFound},
		{name: "internal error", status: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := gin.New()
			router.Use(ProcessingTime())

			router.GET("/", func(c *gin.Context) {
				c.Status(tt.status)
			})

			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/", nil)

			router.ServeHTTP(rec, req)

			if rec.Code != tt.status {
				t.Fatalf(
					"expected status %d, got %d",
					tt.status,
					rec.Code,
				)
			}

			assertProcessingTimeHeader(t, rec)
		})
	}
}

func TestProcessingTime_HeaderExistsWhenWritingBody(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(ProcessingTime())

	router.GET("/", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	if rec.Body.String() != "OK" {
		t.Fatalf("expected body OK, got %q", rec.Body.String())
	}

	assertProcessingTimeHeader(t, rec)
}

func TestProcessingTime_Redirect(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(ProcessingTime())

	router.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusFound, "https://example.com")
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusFound {
		t.Fatalf("expected status 302, got %d", rec.Code)
	}

	if location := rec.Header().Get("Location"); location != "https://example.com" {
		t.Errorf("unexpected Location header: %s", location)
	}

	assertProcessingTimeHeader(t, rec)
}

func assertProcessingTimeHeader(
	t *testing.T,
	rec *httptest.ResponseRecorder,
) {
	t.Helper()

	value := rec.Header().Get("X-Processing-Time-Micros")
	if value == "" {
		t.Fatal("X-Processing-Time-Micros header is missing")
	}

	duration, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		t.Fatalf("invalid processing time value %q: %v", value, err)
	}

	if duration < 0 {
		t.Errorf("processing time cannot be negative: %d", duration)
	}
}
