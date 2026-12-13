package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"url-shortener/modules/link/domain"
	"url-shortener/modules/link/domain/entity"
)

type LinkUseCase interface {
	CreateLink(ctx context.Context, longURL string, ttlSeconds *int64) (*entity.Link, error)
	RedirectLink(ctx context.Context, code string) (*entity.Link, error)
	GetStats(ctx context.Context, code string) (*entity.Link, error)
}

type HTTPHandler struct {
	service LinkUseCase
	baseURL string
}

func New(service LinkUseCase, baseURL string) *HTTPHandler {
	return &HTTPHandler{
		service: service,
		baseURL: strings.TrimRight(baseURL, "/"),
	}
}

func (h *HTTPHandler) RegisterRoutes(router gin.IRouter) {
	router.POST("/api/v1/links", h.CreateLink)
	router.GET("/s/:code", h.RedirectLink)
	router.GET("/api/v1/stats/:code", h.GetStats)
}

func (h *HTTPHandler) CreateLink(c *gin.Context) {
	var req CreateLinkRequest

	if err := decodeJSON(c, &req); err != nil {
		writeError(c, http.StatusBadRequest, "INVALID_REQUEST", "Invalid JSON request")
		return
	}

	link, err := h.service.CreateLink(
		c.Request.Context(),
		req.LongURL,
		req.TTLSeconds,
	)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, toCreateLinkResponse(link, h.baseURL))
}

func (h *HTTPHandler) RedirectLink(c *gin.Context) {
	link, err := h.service.RedirectLink(
		c.Request.Context(),
		c.Param("code"),
	)
	if err != nil {
		handleError(c, err)
		return
	}

	c.Redirect(http.StatusFound, link.LongURL)
}

func (h *HTTPHandler) GetStats(c *gin.Context) {
	link, err := h.service.GetStats(
		c.Request.Context(),
		c.Param("code"),
	)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, toLinkStatsResponse(link))
}

func decodeJSON(c *gin.Context, dst any) error {
	c.Request.Body = http.MaxBytesReader(
		c.Writer,
		c.Request.Body,
		1<<20,
	)

	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		return err
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return errors.New("request must contain only one JSON object")
		}
		return err
	}

	return nil
}

func handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidURL),
		errors.Is(err, domain.ErrInvalidTTL),
		errors.Is(err, domain.ErrInvalidLink):
		writeError(c, http.StatusBadRequest, "INVALID_REQUEST", err.Error())

	case errors.Is(err, domain.ErrNotFound),
		errors.Is(err, domain.ErrLinkExpired):
		writeError(c, http.StatusNotFound, "NOT_FOUND", "Link not found or expired")

	default:
		writeError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "An internal error occurred")
	}
}

func writeError(
	c *gin.Context,
	status int,
	code string,
	message string,
) {
	c.JSON(status, gin.H{
		"error": gin.H{
			"code":    code,
			"message": message,
		},
	})
}
