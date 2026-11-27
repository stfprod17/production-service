package storage

import (
	"context"
	"database/sql"
	sq "github.com/Masterminds/squirrel"
	"production_service/internal/controller/grpc/v1/product"
	"production_service/internal/domain/product/model"
	psql "production_service/pkg/client/postgresql"
	db "production_service/pkg/client/postgresql/model"
	"production_service/pkg/logging"
)

type ProductStorage struct {
	queryBuilder sq.StatementBuilderType
	client       PostgreSQLClient
	logger       logging.Logger
}

func NewProductStorage(c PostgreSQLClient, l logging.Logger) *ProductStorage {
	return &ProductStorage{queryBuilder: sq.StatementBuilder.PlaceholderFormat(sq.Dollar), client: c, logger: l}
}

const table = "public.products"

func (s *ProductStorage) All(c context.Context, limit, offset uint64, options model.ListOptions) ([]model.Product, error) {
	q := s.queryBuilder.Select("id", "name", "description", "image_id", "price", "currency_id", "rating", "category_id", "specification", "created_at", "updated_at").From(table)
	if options.Name != "" {
		q = q.Where(sq.ILike{"name": "%" + options.Name + "%"})
	}
	if options.Description != "" {
		q = q.Where(sq.ILike{"description": "%" + options.Description + "%"})
	}
	if options.CategoryID != "" {
		q = q.Where(sq.Eq{"category_id": options.CategoryID})
	}
	if options.MinPrice != nil {
		q = q.Where(sq.GtOrEq{"price": *options.MinPrice})
	}
	if options.MaxPrice != nil {
		q = q.Where(sq.LtOrEq{"price": *options.MaxPrice})
	}
	column := "created_at"
	switch options.Sort {
	case "name", "price", "rating", "created_at":
		column = options.Sort
	}
	direction := "ASC"
	if options.Desc {
		direction = "DESC"
	}
	q = q.OrderBy(column + " " + direction).Limit(limit).Offset(offset)
	sqlText, args, e := q.ToSql()
	if e != nil {
		return nil, db.ErrCreateQuery(e)
	}
	rows, e := s.client.Query(c, sqlText, args...)
	if e != nil {
		return nil, db.ErrDoQuery(psql.ParsePgError(e))
	}
	defer rows.Close()
	out := make([]model.Product, 0)
	for rows.Next() {
		var p model.Product
		var image sql.NullString
		if e = rows.Scan(&p.Id, &p.Name, &p.Description, &image, &p.Price, &p.CurrencyID, &p.Rating, &p.CategoryID, &p.Specification, &p.CreatedAt, &p.UpdatedAt); e != nil {
			return nil, db.ErrScan(psql.ParsePgError(e))
		}
		if image.Valid {
			p.ImageID = &image.String
		}
		out = append(out, p)
	}
	if e = rows.Err(); e != nil {
		return nil, db.ErrDoQuery(psql.ParsePgError(e))
	}
	return out, nil
}
func (s *ProductStorage) Create(c context.Context, d product.CreateProductDTO) (model.Product, error) {
	q := s.queryBuilder.Insert(table).Columns("name", "description", "image_id", "price", "currency_id", "rating", "category_id", "specification").Values(d.Name, d.Description, d.ImageID, d.Price, d.CurrencyID, d.Rating, d.CategoryID, d.Specification).Suffix("RETURNING id,name,description,image_id,price,currency_id,rating,category_id,specification,created_at,updated_at")
	sqlText, args, e := q.ToSql()
	if e != nil {
		return model.Product{}, db.ErrCreateQuery(e)
	}
	var p model.Product
	var image sql.NullString
	if e = s.client.QueryRow(c, sqlText, args...).Scan(&p.Id, &p.Name, &p.Description, &image, &p.Price, &p.CurrencyID, &p.Rating, &p.CategoryID, &p.Specification, &p.CreatedAt, &p.UpdatedAt); e != nil {
		return model.Product{}, db.ErrScan(psql.ParsePgError(e))
	}
	if image.Valid {
		p.ImageID = &image.String
	}
	return p, nil
}

func (s *ProductStorage) Get(c context.Context, id string) (model.Product, error) {
	q := s.queryBuilder.Select("id", "name", "description", "image_id", "price", "currency_id", "rating", "category_id", "specification", "created_at", "updated_at").From(table).Where(sq.Eq{"id": id})
	sqlText, args, err := q.ToSql()
	if err != nil {
		return model.Product{}, db.ErrCreateQuery(err)
	}
	var p model.Product
	var image sql.NullString
	if err = s.client.QueryRow(c, sqlText, args...).Scan(&p.Id, &p.Name, &p.Description, &image, &p.Price, &p.CurrencyID, &p.Rating, &p.CategoryID, &p.Specification, &p.CreatedAt, &p.UpdatedAt); err != nil {
		return model.Product{}, psql.ParsePgError(err)
	}
	if image.Valid {
		p.ImageID = &image.String
	}
	return p, nil
}

func (s *ProductStorage) Update(c context.Context, id string, d product.CreateProductDTO) (model.Product, error) {
	q := s.queryBuilder.Update(table).Set("name", d.Name).Set("description", d.Description).Set("image_id", d.ImageID).Set("price", d.Price).Set("currency_id", d.CurrencyID).Set("rating", d.Rating).Set("category_id", d.CategoryID).Set("specification", d.Specification).Set("updated_at", sq.Expr("now()")).Where(sq.Eq{"id": id}).Suffix("RETURNING id,name,description,image_id,price,currency_id,rating,category_id,specification,created_at,updated_at")
	sqlText, args, err := q.ToSql()
	if err != nil {
		return model.Product{}, db.ErrCreateQuery(err)
	}
	var p model.Product
	var image sql.NullString
	if err = s.client.QueryRow(c, sqlText, args...).Scan(&p.Id, &p.Name, &p.Description, &image, &p.Price, &p.CurrencyID, &p.Rating, &p.CategoryID, &p.Specification, &p.CreatedAt, &p.UpdatedAt); err != nil {
		return model.Product{}, psql.ParsePgError(err)
	}
	if image.Valid {
		p.ImageID = &image.String
	}
	return p, nil
}

func (s *ProductStorage) Delete(c context.Context, id string) error {
	q := s.queryBuilder.Delete(table).Where(sq.Eq{"id": id})
	sqlText, args, err := q.ToSql()
	if err != nil {
		return db.ErrCreateQuery(err)
	}
	_, err = s.client.Exec(c, sqlText, args...)
	if err != nil {
		return db.ErrDoQuery(psql.ParsePgError(err))
	}
	return nil
}
