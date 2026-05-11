package dal

import "errors"

var (
	ErrProductNotFound       = errors.New("product not found")
	ErrProductInsufficientStock = errors.New("insufficient stock")
)
