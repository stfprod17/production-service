package product

import (
	"context"
	pb "github.com/stfprod17/production-service-contracts/gen/go/prod/products/v1"
	"production_service/internal/domain/product/model"
)

type service interface {
	All(context.Context, uint64, uint64, model.ListOptions) ([]model.Product, error)
	Create(context.Context, CreateProductDTO) (model.Product, error)
	Get(context.Context, string) (model.Product, error)
	Update(context.Context, string, CreateProductDTO) (model.Product, error)
	Delete(context.Context, string) error
}
type server struct {
	pb.UnimplementedProductServiceServer
	service service
}

func NewServer(s any, _ pb.UnimplementedProductServiceServer) pb.ProductServiceServer {
	v, _ := s.(service)
	return &server{service: v}
}
func (s *server) CreateProduct(c context.Context, r *pb.CreateProductRequest) (*pb.CreateProductResponse, error) {
	p, e := s.service.Create(c, *CreateNewProductDTOFromPB(r))
	if e != nil {
		return nil, e
	}
	return &pb.CreateProductResponse{Product: toPB(p)}, nil
}
func (s *server) AllProducts(c context.Context, r *pb.AllProductsRequest) (*pb.AllProductsResponse, error) {
	var l, o uint64
	if r != nil && r.GetPagination() != nil {
		l, o = r.GetPagination().GetLimit(), r.GetPagination().GetOffset()
	}
	items, e := s.service.All(c, l, o, model.ListOptions{})
	if e != nil {
		return nil, e
	}
	out := make([]*pb.Product, 0, len(items))
	for _, p := range items {
		out = append(out, toPB(p))
	}
	return &pb.AllProductsResponse{Products: out}, nil
}
func (s *server) GetProduct(c context.Context, r *pb.GetProductRequest) (*pb.GetProductResponse, error) {
	p, e := s.service.Get(c, r.GetId())
	if e != nil {
		return nil, e
	}
	return &pb.GetProductResponse{Product: toPB(p)}, nil
}
func (s *server) UpdateProduct(c context.Context, r *pb.UpdateProductRequest) (*pb.UpdateProductResponse, error) {
	if r.GetProduct() == nil {
		return nil, context.Canceled
	}
	p, e := s.service.Update(c, r.GetId(), *CreateNewProductDTOFromPB(r.GetProduct()))
	if e != nil {
		return nil, e
	}
	return &pb.UpdateProductResponse{Product: toPB(p)}, nil
}
func (s *server) DeleteProduct(c context.Context, r *pb.DeleteProductRequest) (*pb.DeleteProductResponse, error) {
	if e := s.service.Delete(c, r.GetId()); e != nil {
		return nil, e
	}
	return &pb.DeleteProductResponse{}, nil
}
func toPB(p model.Product) *pb.Product {
	var image string
	if p.ImageID != nil {
		image = *p.ImageID
	}
	var updated int64
	if p.UpdatedAt != nil {
		updated = p.UpdatedAt.Unix()
	}
	return &pb.Product{Id: p.Id, Name: p.Name, Description: p.Description, ImageId: image, Price: p.Price, CurrencyId: p.CurrencyID, Rating: p.Rating, CategoryId: p.CategoryID, Specification: p.Specification, CreatedAt: p.CreatedAt.Unix(), UpdatedAt: updated}
}
