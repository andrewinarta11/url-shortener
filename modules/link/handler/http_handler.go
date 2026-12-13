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

	httperrors "url-shortener/platform/http/errors"
)

const code = "code"

type LinkUseCase interface {
	CreateLink(ctx context.Context, longURL string, ttl_seconds *int64) (*entity.Link, error)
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

func (h *HTTPHandler) CreateLink(c *gin.Context) {
	var req CreateLinkRequest

	if err := decodeJSON(c, &req); err != nil {
		writeError(c, http.StatusBadRequest, httperrors.CodeInvalidRequest, httperrors.MessageInvalidJSON)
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
		c.Param(code),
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
		c.Param(code),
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
			return errors.New(httperrors.MessageInvalidObject)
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
		writeError(c, http.StatusBadRequest, httperrors.CodeInvalidRequest, httperrors.MessageInvalidJSON)

	case errors.Is(err, domain.ErrNotFound),
		errors.Is(err, domain.ErrLinkExpired):
		writeError(c, http.StatusNotFound, httperrors.CodeNotFound, httperrors.MessageNotFound)

	default:
		writeError(c, http.StatusInternalServerError, httperrors.CodeInternal, httperrors.MessageInternal)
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
