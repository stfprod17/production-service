package postgresql

import (
	"context"
	"github.com/jackc/pgx/v4/pgxpool"
	psql "production_service/pkg/client/postgresql"
	"time"
)

func NewClient(ctx context.Context, maxAttempts int, maxDelay time.Duration, dsn string, binary bool) (*pgxpool.Pool, error) {
	return psql.NewClient(ctx, maxAttempts, maxDelay, dsn, binary)
}
