package product

import "context"

type Repository interface {
	Create(ctx context.Context, product *Product) error

	GetByID(ctx context.Context, id int64) (*Product, error)

	List(ctx context.Context, limit, offset int) ([]Product, error)

	Update(ctx context.Context, id int64, updates UpdateProductRequest) error

	Delete(ctx context.Context, id int64) error
}
