package storage

import (
	"production_service/pkg/logging"

	psql "production_service/pkg/client/postgresql"
)

type CategoryStorage struct {
	client psql.Client
	logger *logging.Logger
}
