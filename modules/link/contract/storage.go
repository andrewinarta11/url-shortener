package contract

import (
	"context"
	"time"

	"url-shortener/modules/link/domain/entity"
)

type Storage interface {
	Create(ctx context.Context, link *entity.Link) error

	Get(ctx context.Context, code string) (*entity.Link, error)

	Redirect(
		ctx context.Context,
		code string,
		now time.Time,
	) (*entity.Link, error)

	GetStats(ctx context.Context, code string) (*entity.Link, error)

	DeleteExpired(ctx context.Context, cutoff time.Time) (int, error)
}
