package querybuilder

import (
	"fmt"
	"strings"

	"gorm.io/gorm"
)

type QueryBuilder[T any] struct {
	db    *gorm.DB
	query map[string]string
}

func New[T any](db *gorm.DB, query map[string]string) *QueryBuilder[T] {
	return &QueryBuilder[T]{
		db:    db,
		query: query,
	}
}

func (qb *QueryBuilder[T]) Search(searchableFields []string) *QueryBuilder[T] {
	searchTerm, ok := qb.query["searchTerm"]
	if !ok || searchTerm == "" {
		return qb
	}

	var conditions []string
	var args []interface{}

	for _, field := range searchableFields {
		conditions = append(conditions, fmt.Sprintf("%s ILIKE ?", field))
		args = append(args, "%"+searchTerm+"%")
	}

	if len(conditions) > 0 {
		qb.db = qb.db.Where(strings.Join(conditions, " OR "), args...)
	}

	return qb
}

func (qb *QueryBuilder[T]) Filter() *QueryBuilder[T] {
	excludeFields := map[string]bool{
		"searchTerm": true,
		"sort":       true,
		"limit":      true,
		"page":       true,
		"fields":     true,
	}

	for key, value := range qb.query {
		if !excludeFields[key] {
			qb.db = qb.db.Where(fmt.Sprintf("%s = ?", key), value)
		}
	}

	return qb
}

func (qb *QueryBuilder[T]) Sort() *QueryBuilder[T] {
	sort, ok := qb.query["sort"]
	if !ok || sort == "" {
		sort = "-created_at"
	}

	// "-createdAt" → "created_at DESC", "createdAt" → "created_at ASC"
	parts := strings.Split(sort, ",")
	var orderClauses []string

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if strings.HasPrefix(part, "-") {
			field := toSnakeCase(part[1:])
			orderClauses = append(orderClauses, field+" DESC")
		} else {
			field := toSnakeCase(part)
			orderClauses = append(orderClauses, field+" ASC")
		}
	}

	qb.db = qb.db.Order(strings.Join(orderClauses, ", "))
	return qb
}

func (qb *QueryBuilder[T]) Paginate() *QueryBuilder[T] {
	page := 1
	limit := 10

	if p, ok := qb.query["page"]; ok {
		fmt.Sscanf(p, "%d", &page)
	}
	if l, ok := qb.query["limit"]; ok {
		fmt.Sscanf(l, "%d", &limit)
	}

	if page < 1 {
		page = 1
	}

	skip := (page - 1) * limit
	qb.db = qb.db.Offset(skip).Limit(limit)
	return qb
}

func (qb *QueryBuilder[T]) Fields() *QueryBuilder[T] {
	fields, ok := qb.query["fields"]
	if !ok || fields == "" {
		return qb
	}

	selectedFields := strings.Split(fields, ",")
	qb.db = qb.db.Select(selectedFields)
	return qb
}

// সব records fetch করে
func (qb *QueryBuilder[T]) Execute() ([]T, error) {
	var results []T
	err := qb.db.Find(&results).Error
	return results, err
}

// Pagination meta সহ
type PaginationMeta struct {
	Page      int   `json:"page"`
	Limit     int   `json:"limit"`
	Total     int64 `json:"total"`
	TotalPage int   `json:"totalPage"`
}

func (qb *QueryBuilder[T]) CountTotal() (PaginationMeta, error) {
	var total int64
	var model T

	// Pagination offset/limit ছাড়া count করো
	err := qb.db.Model(&model).Count(&total).Error
	if err != nil {
		return PaginationMeta{}, err
	}

	page := 1
	limit := 10

	if p, ok := qb.query["page"]; ok {
		fmt.Sscanf(p, "%d", &page)
	}
	if l, ok := qb.query["limit"]; ok {
		fmt.Sscanf(l, "%d", &limit)
	}

	totalPage := int(total) / limit
	if int(total)%limit != 0 {
		totalPage++
	}

	return PaginationMeta{
		Page:      page,
		Limit:     limit,
		Total:     total,
		TotalPage: totalPage,
	}, nil
}

// camelCase → snake_case helper
func toSnakeCase(s string) string {
	var result strings.Builder
	for i, r := range s {
		if r >= 'A' && r <= 'Z' && i > 0 {
			result.WriteRune('_')
		}
		result.WriteRune(r)
	}
	return strings.ToLower(result.String())
}