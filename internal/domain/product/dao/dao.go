package dao

import (
	"production_service/internal/domain/product/storage"
	"production_service/pkg/logging"
)

func NewProductStorage(c storage.PostgreSQLClient) *storage.ProductStorage {
	return storage.NewProductStorage(c, logging.NewLogger())
}
