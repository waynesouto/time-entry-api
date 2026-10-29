package postgres

import (
	"context"

	"github.com/waynesouto/chronos/internal/shared/dto"
	"gorm.io/gorm"
)

func PaginatedQuery[T any](
	ctx context.Context,
	query gorm.ChainInterface[T],
	p dto.Paginator,
) (dto.Page[T], error) {
	p.Normalize()

	total, err := query.Count(ctx, "id")
	if err != nil {
		return dto.Page[T]{}, err
	}

	items, err := query.
		Limit(p.Size).
		Offset(p.Offset()).
		Find(ctx)
	if err != nil {
		return dto.Page[T]{}, err
	}
	if items == nil {
		items = []T{}
	}

	return dto.Page[T]{
		Data: items,
		Pagination: dto.Pagination{
			PageSize:    p.Size,
			CurrentPage: p.Page,
			TotalPages:  int((total + int64(p.Size) - 1) / int64(p.Size)),
			TotalCount:  total,
		},
	}, nil
}

func Like(value *string) string {
	return "%" + *value + "%"
}
