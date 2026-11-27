package product

import (
	"fmt"
	pb_prod_products "github.com/stfprod17/production-service-contracts/gen/go/prod/products/v1"
	"strings"
)

type CreateProductDTO struct {
	Name          string  `json:"name"`
	Description   string  `json:"description"`
	ImageID       *string `json:"image_id"`
	Price         int64   `json:"price"`
	CurrencyID    uint32  `json:"currency_id"`
	Rating        uint32  `json:"rating"`
	CategoryID    string  `json:"category_id"`
	Specification string  `json:"specification"`
}

func CreateNewProductDTOFromPB(p *pb_prod_products.CreateProductRequest) *CreateProductDTO {
	return &CreateProductDTO{Name: p.GetName(), Description: p.GetDescription(), ImageID: stringPtr(p.GetImageId()), Price: p.GetPrice(), CurrencyID: p.GetCurrencyId(), Rating: p.GetRating(), CategoryID: p.GetCategoryId(), Specification: p.GetSpecification()}
}
func stringPtr(v string) *string {
	if v == "" {
		return nil
	}
	return &v
}
func (d CreateProductDTO) Validate() error {
	if strings.TrimSpace(d.Name) == "" {
		return fmt.Errorf("name is required")
	}
	if d.Price < 0 {
		return fmt.Errorf("price must be non-negative")
	}
	if d.CurrencyID == 0 {
		return fmt.Errorf("currency_id must be greater than zero")
	}
	if d.CategoryID == "" {
		return fmt.Errorf("category_id is required")
	}
	if d.Rating > 5 {
		return fmt.Errorf("rating must be between 0 and 5")
	}
	return nil
}
