package product

import "errors"

var (
	ErrProductNotFound = errors.New("product not found")

	ErrInvalidName        = errors.New("product name must contain 1-100 characters")
	ErrNegativePrice      = errors.New("product price cannot be negative")
	ErrNegativeStock      = errors.New("product stock cannot be negative")
	ErrInvalidPagination  = errors.New("invalid pagination parameters")
	ErrEmptyUpdateRequest = errors.New("update request cannot be empty")
)
