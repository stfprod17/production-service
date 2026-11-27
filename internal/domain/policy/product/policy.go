package product

import (
	"context"
	"production_service/internal/controller/grpc/v1/product"
	"production_service/internal/domain/product/model"
)

type Service interface {
	All(context.Context, uint64, uint64, model.ListOptions) ([]model.Product, error)
	Create(context.Context, product.CreateProductDTO) (model.Product, error)
	Get(context.Context, string) (model.Product, error)
	Update(context.Context, string, product.CreateProductDTO) (model.Product, error)
	Delete(context.Context, string) error
}
type Policy struct{ service Service }

func NewProductPolicy(s Service, _ any, _ any) *Policy { return &Policy{service: s} }
func (p *Policy) All(c context.Context, l, o uint64, opt model.ListOptions) ([]model.Product, error) {
	return p.service.All(c, l, o, opt)
}
func (p *Policy) Create(c context.Context, d product.CreateProductDTO) (model.Product, error) {
	return p.service.Create(c, d)
}
func (p *Policy) Get(c context.Context, id string) (model.Product, error) {
	return p.service.Get(c, id)
}
func (p *Policy) Update(c context.Context, id string, d product.CreateProductDTO) (model.Product, error) {
	return p.service.Update(c, id, d)
}
func (p *Policy) Delete(c context.Context, id string) error { return p.service.Delete(c, id) }
