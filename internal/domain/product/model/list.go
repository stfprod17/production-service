package model

type ListOptions struct {
	Name        string
	Description string
	CategoryID  string
	MinPrice    *int64
	MaxPrice    *int64
	Sort        string
	Desc        bool
}
