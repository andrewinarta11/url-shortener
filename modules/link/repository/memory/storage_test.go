package memory

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"url-shortener/modules/link/domain"
	"url-shortener/modules/link/domain/entity"
)

func newTestLink() *entity.Link {
	return &entity.Link{
		Code:      "AbCd2345",
		LongURL:   "https://example.com",
		CreatedAt: time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC),
		ExpiresAt: time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC),
	}
}

func TestCreateAndGet(t *testing.T) {
	storage := NewStorage()
	ctx := context.Background()
	link := newTestLink()

	if err := storage.Create(ctx, link); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	got, err := storage.Get(ctx, link.Code)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if got.Code != link.Code {
		t.Errorf("expected code %q, got %q", link.Code, got.Code)
	}
}

func TestCreate_DuplicateCode(t *testing.T) {
	storage := NewStorage()
	ctx := context.Background()
	link := newTestLink()

	if err := storage.Create(ctx, link); err != nil {
		t.Fatal(err)
	}

	err := storage.Create(ctx, link)
	if !errors.Is(err, domain.ErrCodeAlreadyExists) {
		t.Errorf("expected ErrCodeAlreadyExists, got %v", err)
	}
}

func TestGet_NotFound(t *testing.T) {
	storage := NewStorage()

	_, err := storage.Get(context.Background(), "missing")
	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestRedirect_ExpiredLink(t *testing.T) {
	storage := NewStorage()
	ctx := context.Background()
	link := newTestLink()

	if err := storage.Create(ctx, link); err != nil {
		t.Fatal(err)
	}

	_, err := storage.Redirect(ctx, link.Code, link.ExpiresAt)
	if !errors.Is(err, domain.ErrLinkExpired) {
		t.Errorf("expected ErrLinkExpired, got %v", err)
	}

	got, err := storage.Get(ctx, link.Code)
	if err != nil {
		t.Fatal(err)
	}

	if got.ClickCount != 0 {
		t.Errorf("expected 0 clicks, got %d", got.ClickCount)
	}
}

func TestRedirect_ConcurrentClicks(t *testing.T) {
	storage := NewStorage()
	ctx := context.Background()
	link := newTestLink()

	if err := storage.Create(ctx, link); err != nil {
		t.Fatal(err)
	}

	const requests = 100

	now := time.Date(2026, 12, 13, 11, 0, 0, 0, time.UTC)

	var wg sync.WaitGroup
	errs := make(chan error, requests)

	for i := 0; i < requests; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			_, err := storage.Redirect(ctx, link.Code, now)
			if err != nil {
				errs <- err
			}
		}()
	}

	wg.Wait()
	close(errs)

	for err := range errs {
		t.Errorf("Redirect() error = %v", err)
	}

	got, err := storage.GetStats(ctx, link.Code)
	if err != nil {
		t.Fatal(err)
	}

	if got.ClickCount != requests {
		t.Errorf("expected %d clicks, got %d", requests, got.ClickCount)
	}

	if got.LastAccessedAt == nil {
		t.Error("expected LastAccessedAt to be set")
	}
}

func TestGetStats_ExpiredLink(t *testing.T) {
	storage := NewStorage()
	ctx := context.Background()
	link := newTestLink()

	if err := storage.Create(ctx, link); err != nil {
		t.Fatal(err)
	}

	_, err := storage.Redirect(ctx, link.Code, link.ExpiresAt)
	if !errors.Is(err, domain.ErrLinkExpired) {
		t.Fatalf("expected ErrLinkExpired, got %v", err)
	}

	got, err := storage.GetStats(ctx, link.Code)
	if err != nil {
		t.Fatalf("GetStats() should still work: %v", err)
	}

	if got.Code != link.Code {
		t.Errorf("expected code %q, got %q", link.Code, got.Code)
	}
}

func TestDeleteExpired(t *testing.T) {
	storage := NewStorage()
	ctx := context.Background()

	link := newTestLink()

	if err := storage.Create(ctx, link); err != nil {
		t.Fatal(err)
	}

	deleted, err := storage.DeleteExpired(ctx, link.ExpiresAt)
	if err != nil {
		t.Fatal(err)
	}

	if deleted != 1 {
		t.Errorf("expected 1 deleted link, got %d", deleted)
	}

	_, err = storage.Get(ctx, link.Code)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("expected ErrNotFound after cleanup, got %v", err)
	}
}
