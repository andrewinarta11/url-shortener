package memory

import (
	"context"
	"sync"
	"time"

	"url-shortener/modules/link/domain"
	"url-shortener/modules/link/domain/entity"
)

type Storage struct {
	mu    sync.RWMutex
	links map[string]*entity.Link
}

func NewStorage() *Storage {
	return &Storage{
		links: make(map[string]*entity.Link),
	}
}

func cloneLink(link *entity.Link) *entity.Link {
	if link == nil {
		return nil
	}

	cloned := *link

	if link.LastAccessedAt != nil {
		lastAccessed := *link.LastAccessedAt
		cloned.LastAccessedAt = &lastAccessed
	}

	return &cloned
}

func (s *Storage) Create(
	ctx context.Context,
	link *entity.Link,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if link == nil || link.Code == "" {
		return domain.ErrInvalidLink
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.links[link.Code]; exists {
		return domain.ErrCodeAlreadyExists
	}

	s.links[link.Code] = cloneLink(link)

	return nil
}

func (s *Storage) Get(
	ctx context.Context,
	code string,
) (*entity.Link, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	link, exists := s.links[code]
	if !exists {
		return nil, domain.ErrNotFound
	}

	return cloneLink(link), nil
}

func (s *Storage) Redirect(
	ctx context.Context,
	code string,
	now time.Time,
) (*entity.Link, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	// Exclusive lock ensures expiration check and click
	// update happen atomically.
	s.mu.Lock()
	defer s.mu.Unlock()

	link, exists := s.links[code]
	if !exists {
		return nil, domain.ErrNotFound
	}

	if !now.Before(link.ExpiresAt) {
		return nil, domain.ErrLinkExpired
	}

	link.ClickCount++
	link.LastAccessedAt = &now

	return cloneLink(link), nil
}

func (s *Storage) GetStats(
	ctx context.Context,
	code string,
) (*entity.Link, error) {
	// Expired links remain available for statistics
	// until the cleanup process removes them.
	return s.Get(ctx, code)
}

func (s *Storage) DeleteExpired(
	ctx context.Context,
	cutoff time.Time,
) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	deleted := 0

	for code, link := range s.links {
		if !link.ExpiresAt.After(cutoff) {
			delete(s.links, code)
			deleted++
		}
	}

	return deleted, nil
}

// Compile-time check that Storage implements the contract.
var _ interface {
	Create(context.Context, *entity.Link) error
	Get(context.Context, string) (*entity.Link, error)
	Redirect(context.Context, string, time.Time) (*entity.Link, error)
	GetStats(context.Context, string) (*entity.Link, error)
	DeleteExpired(context.Context, time.Time) (int, error)
} = (*Storage)(nil)
