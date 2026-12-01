package product

import (
	"context"
	"unicode/utf8"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) CreateProduct(ctx context.Context, product *Product) error {
	switch {
	case product == nil:
		return ErrInvalidName
	case utf8.RuneCountInString(product.Name) == 0 ||
		utf8.RuneCountInString(product.Name) > 100:
		return ErrInvalidName
	case product.Price < 0:
		return ErrNegativePrice
	case product.Stock < 0:
		return ErrNegativeStock
	}

	return s.repo.Create(ctx, product)
}
func (s *Service) GetProductByID(ctx context.Context, id int64) (*Product, error) {
	if id <= 0 {
		return nil, ErrProductNotFound
	}

	return s.repo.GetByID(ctx, id)
}

func (s *Service) ListProducts(ctx context.Context, limit, offset int) ([]Product, error) {
	if limit <= 0 || limit > 100 || offset < 0 {
		return nil, ErrInvalidPagination
	}

	return s.repo.List(ctx, limit, offset)
}

func (s *Service) UpdateProduct(ctx context.Context, id int64, updates UpdateProductRequest) error {
	switch {
	case id <= 0:
		return ErrProductNotFound
	case updates.Name != nil &&
		(utf8.RuneCountInString(*updates.Name) == 0 ||
			utf8.RuneCountInString(*updates.Name) > 100):
		return ErrInvalidName
	case updates.Price != nil && *updates.Price < 0:
		return ErrNegativePrice
	case updates.Stock != nil && *updates.Stock < 0:
		return ErrNegativeStock
	case updates.Name == nil &&
		updates.Description == nil &&
		updates.Price == nil &&
		updates.Stock == nil:
		return ErrEmptyUpdateRequest
	}

	return s.repo.Update(ctx, id, updates)
}

func (s *Service) DeleteProduct(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrProductNotFound
	}

	return s.repo.Delete(ctx, id)
}
