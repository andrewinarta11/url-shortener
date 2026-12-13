package service

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"url-shortener/modules/link/contract"
	"url-shortener/modules/link/domain"
	"url-shortener/modules/link/domain/entity"
	"url-shortener/platform/clock"
)

const (
	DefaultTTL     = 24 * time.Hour
	MinTTL         = 60 * time.Second
	MaxTTL         = 30 * 24 * time.Hour
	MaxURLLength   = 2048
	MaxCodeRetries = 5
)

type LinkService struct {
	storage       contract.Storage
	clock         clock.Clock
	codeGenerator CodeGenerator
	baseURL       string
}

func New(
	storage contract.Storage,
	appClock clock.Clock,
	baseURL string,
) *LinkService {
	return NewWithGenerator(
		storage,
		appClock,
		baseURL,
		NewCodeGenerator(),
	)
}

// NewWithGenerator allows tests to inject a deterministic generator.
func NewWithGenerator(
	storage contract.Storage,
	appClock clock.Clock,
	baseURL string,
	generator CodeGenerator,
) *LinkService {
	return &LinkService{
		storage:       storage,
		clock:         appClock,
		codeGenerator: generator,
		baseURL:       strings.TrimRight(baseURL, "/"),
	}
}

func (s *LinkService) CreateLink(
	ctx context.Context,
	longURL string,
	ttl_seconds *int64,
) (*entity.Link, error) {
	if err := validateURL(longURL); err != nil {
		return nil, err
	}

	ttl, err := validateTTL(ttl_seconds)
	if err != nil {
		return nil, err
	}

	now := s.clock.Now().UTC()

	link := &entity.Link{
		LongURL:   longURL,
		CreatedAt: now,
		ExpiresAt: now.Add(ttl),
	}

	for attempt := 0; attempt < MaxCodeRetries; attempt++ {
		code, err := s.codeGenerator.Generate()
		if err != nil {
			return nil, fmt.Errorf(
				"%w: %v",
				domain.ErrCodeGeneration,
				err,
			)
		}

		link.Code = code

		err = s.storage.Create(ctx, link)
		if err == nil {
			return link, nil
		}

		if errors.Is(err, domain.ErrCodeAlreadyExists) {
			continue
		}

		return nil, err
	}

	return nil, domain.ErrStorage
}

func (s *LinkService) RedirectLink(
	ctx context.Context,
	code string,
) (*entity.Link, error) {
	if code == "" {
		return nil, domain.ErrNotFound
	}

	return s.storage.Redirect(
		ctx,
		code,
		s.clock.Now().UTC(),
	)
}

func (s *LinkService) GetStats(
	ctx context.Context,
	code string,
) (*entity.Link, error) {
	if code == "" {
		return nil, domain.ErrNotFound
	}

	return s.storage.GetStats(ctx, code)
}

func validateURL(rawURL string) error {
	if rawURL == "" || len(rawURL) > MaxURLLength {
		return domain.ErrInvalidURL
	}

	parsed, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return domain.ErrInvalidURL
	}

	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return domain.ErrInvalidURL
	}

	if parsed.Hostname() == "" {
		return domain.ErrInvalidURL
	}

	return nil
}

func validateTTL(ttl_seconds *int64) (time.Duration, error) {
	if ttl_seconds == nil {
		return DefaultTTL, nil
	}

	minSeconds := int64(MinTTL / time.Second)
	maxSeconds := int64(MaxTTL / time.Second)

	if *ttl_seconds < minSeconds || *ttl_seconds > maxSeconds {
		return 0, domain.ErrInvalidTTL
	}

	return time.Duration(*ttl_seconds) * time.Second, nil
}
