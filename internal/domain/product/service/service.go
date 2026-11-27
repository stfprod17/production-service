package service

import (
	"context"
	"fmt"
	"production_service/internal/controller/grpc/v1/product"
	"production_service/internal/domain/product/model"
)

type repository interface {
	All(context.Context, uint64, uint64, model.ListOptions) ([]model.Product, error)
	Create(context.Context, product.CreateProductDTO) (model.Product, error)
	Get(context.Context, string) (model.Product, error)
	Update(context.Context, string, product.CreateProductDTO) (model.Product, error)
	Delete(context.Context, string) error
}
type Service struct{ repository repository }

func NewProductService(r repository) *Service { return &Service{repository: r} }
func (s *Service) All(c context.Context, l, o uint64, opt model.ListOptions) ([]model.Product, error) {
	if l == 0 {
		l = 20
	}
	if l > 100 {
		l = 100
	}
	return s.repository.All(c, l, o, opt)
}
func (s *Service) Create(c context.Context, d product.CreateProductDTO) (model.Product, error) {
	if e := d.Validate(); e != nil {
		return model.Product{}, e
	}
	return s.repository.Create(c, d)
}
func (s *Service) Get(c context.Context, id string) (model.Product, error) {
	if id == "" {
		return model.Product{}, fmt.Errorf("id is required")
	}
	return s.repository.Get(c, id)
}
func (s *Service) Update(c context.Context, id string, d product.CreateProductDTO) (model.Product, error) {
	if e := d.Validate(); e != nil {
		return model.Product{}, e
	}
	if id == "" {
		return model.Product{}, fmt.Errorf("id is required")
	}
	return s.repository.Update(c, id, d)
}
func (s *Service) Delete(c context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("id is required")
	}
	return s.repository.Delete(c, id)
}
