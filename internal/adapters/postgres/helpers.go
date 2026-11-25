package postgres

import (
	"context"
	"strings"

	"github.com/waynesouto/time-entry-api/internal/shared/dto"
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

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func Like(value string) string {
	return "%" + likeEscaper.Replace(value) + "%"
}

func PeriodInterval[T any, V any](
	query gorm.ChainInterface[T],
	column string,
	start *V,
	end *V,
) gorm.ChainInterface[T] {
	switch {
	case start != nil && end != nil:
		return query.Where(column+" BETWEEN ? AND ?", *start, *end)
	case start != nil:
		return query.Where(column+" >= ?", *start)
	case end != nil:
		return query.Where(column+" <= ?", *end)
	default:
		return query
	}
}
