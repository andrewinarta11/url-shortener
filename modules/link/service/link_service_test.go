package service

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"url-shortener/modules/link/domain"
	"url-shortener/modules/link/domain/entity"
	"url-shortener/modules/link/repository/memory"
)

type fixedClock struct {
	now time.Time
}

func (f fixedClock) Now() time.Time {
	return f.now
}

type sequenceGenerator struct {
	codes []string
	index int
	err   error
}

func (g *sequenceGenerator) Generate() (string, error) {
	if g.err != nil {
		return "", g.err
	}

	if g.index >= len(g.codes) {
		return "", fmt.Errorf("no more test codes")
	}

	code := g.codes[g.index]
	g.index++

	return code, nil
}

func newTestService(generator CodeGenerator) *LinkService {
	return NewWithGenerator(
		memory.NewStorage(),
		fixedClock{
			now: time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC),
		},
		"https://sho.rt",
		generator,
	)
}

func TestCreateLink_Success(t *testing.T) {
	generator := &sequenceGenerator{
		codes: []string{"AbCd2345"},
	}

	svc := newTestService(generator)

	link, err := svc.CreateLink(
		context.Background(),
		"https://example.com/article",
		nil,
	)
	if err != nil {
		t.Fatalf("CreateLink() error = %v", err)
	}

	if link.Code != "AbCd2345" {
		t.Errorf("expected code AbCd2345, got %s", link.Code)
	}

	if link.ExpiresAt.Sub(link.CreatedAt) != DefaultTTL {
		t.Errorf("expected default TTL %v", DefaultTTL)
	}
}

func TestCreateLink_CustomTTL(t *testing.T) {
	generator := &sequenceGenerator{
		codes: []string{"AbCd2345"},
	}

	svc := newTestService(generator)
	ttl := int64(3600)

	link, err := svc.CreateLink(
		context.Background(),
		"https://example.com",
		&ttl,
	)
	if err != nil {
		t.Fatalf("CreateLink() error = %v", err)
	}

	if got := link.ExpiresAt.Sub(link.CreatedAt); got != time.Hour {
		t.Errorf("expected TTL 1h, got %v", got)
	}
}

func TestCreateLink_InvalidURL(t *testing.T) {
	tests := []string{
		"",
		"example.com",
		"ftp://example.com/file",
		"javascript:alert(1)",
		"https:///missing-host",
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			svc := newTestService(&sequenceGenerator{})

			_, err := svc.CreateLink(
				context.Background(),
				input,
				nil,
			)

			if !errors.Is(err, domain.ErrInvalidURL) {
				t.Errorf("expected ErrInvalidURL, got %v", err)
			}
		})
	}
}

func TestCreateLink_InvalidTTL(t *testing.T) {
	tests := []int64{
		0,
		59,
		2592001,
		-1,
	}

	for _, ttl := range tests {
		t.Run(fmt.Sprint(ttl), func(t *testing.T) {
			svc := newTestService(&sequenceGenerator{})

			_, err := svc.CreateLink(
				context.Background(),
				"https://example.com",
				&ttl,
			)

			if !errors.Is(err, domain.ErrInvalidTTL) {
				t.Errorf("expected ErrInvalidTTL, got %v", err)
			}
		})
	}
}

func TestCreateLink_CodeCollisionRetries(t *testing.T) {
	storage := memory.NewStorage()
	ctx := context.Background()

	existing := &entity.Link{
		Code:      "Duplicate",
		LongURL:   "https://existing.com",
		CreatedAt: time.Now().UTC(),
		ExpiresAt: time.Now().UTC().Add(time.Hour),
	}

	if err := storage.Create(ctx, existing); err != nil {
		t.Fatal(err)
	}

	generator := &sequenceGenerator{
		codes: []string{"Duplicate", "Unique23"},
	}

	svc := NewWithGenerator(
		storage,
		fixedClock{now: time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)},
		"https://sho.rt",
		generator,
	)

	link, err := svc.CreateLink(
		ctx,
		"https://new-example.com",
		nil,
	)
	if err != nil {
		t.Fatalf("CreateLink() error = %v", err)
	}

	if link.Code != "Unique23" {
		t.Errorf("expected Unique23, got %s", link.Code)
	}

	if generator.index != 2 {
		t.Errorf("expected 2 generation attempts, got %d", generator.index)
	}
}

func TestCreateLink_CollisionExhausted(t *testing.T) {
	storage := memory.NewStorage()
	ctx := context.Background()

	existing := &entity.Link{
		Code:      "Duplicate",
		LongURL:   "https://existing.com",
		CreatedAt: time.Now().UTC(),
		ExpiresAt: time.Now().UTC().Add(time.Hour),
	}

	if err := storage.Create(ctx, existing); err != nil {
		t.Fatal(err)
	}

	generator := &sequenceGenerator{
		codes: []string{
			"Duplicate",
			"Duplicate",
			"Duplicate",
			"Duplicate",
			"Duplicate",
		},
	}

	svc := NewWithGenerator(
		storage,
		fixedClock{now: time.Now().UTC()},
		"https://sho.rt",
		generator,
	)

	_, err := svc.CreateLink(
		ctx,
		"https://new-example.com",
		nil,
	)

	if !errors.Is(err, domain.ErrStorage) {
		t.Errorf("expected ErrStorage, got %v", err)
	}

	if generator.index != MaxCodeRetries {
		t.Errorf("expected %d attempts, got %d", MaxCodeRetries, generator.index)
	}
}

func TestRedirectLink_Success(t *testing.T) {
	generator := &sequenceGenerator{
		codes: []string{"AbCd2345"},
	}

	svc := newTestService(generator)
	ctx := context.Background()

	link, err := svc.CreateLink(
		ctx,
		"https://example.com",
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	redirected, err := svc.RedirectLink(ctx, link.Code)
	if err != nil {
		t.Fatalf("RedirectLink() error = %v", err)
	}

	if redirected.ClickCount != 1 {
		t.Errorf("expected 1 click, got %d", redirected.ClickCount)
	}
}

func TestGetStats_Success(t *testing.T) {
	svc := newTestService(&sequenceGenerator{
		codes: []string{"AbCd2345"},
	})

	ctx := context.Background()

	link, err := svc.CreateLink(
		ctx,
		"https://example.com",
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	stats, err := svc.GetStats(ctx, link.Code)
	if err != nil {
		t.Fatalf("GetStats() error = %v", err)
	}

	if stats.ClickCount != 0 {
		t.Errorf("expected 0 clicks, got %d", stats.ClickCount)
	}
}
