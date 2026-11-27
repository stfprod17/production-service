package model

import "time"

type Product struct {
	Id            string     `json:"id"`
	Name          string     `json:"name"`
	Description   string     `json:"description"`
	ImageID       *string    `json:"image_id"`
	Price         int64      `json:"price"`
	CurrencyID    uint32     `json:"currency_id"`
	Rating        uint32     `json:"rating"`
	CategoryID    string     `json:"category_id"`
	Specification string     `json:"specification"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     *time.Time `json:"updated_at,omitempty"`
}
