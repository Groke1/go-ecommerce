package entity

import "errors"

var (
	ErrProductNotFound = errors.New("product not found")
)

type Product struct {
	Name  string
	Price uint32
}
