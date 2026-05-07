package data

import (
	"fmt"
	"strings"
)

// Op is the comparison operator of a single [Predicate].
type Op string

const (
	OpEq    Op = "eq"
	OpNe    Op = "ne"
	OpLt    Op = "lt"
	OpLte   Op = "lte"
	OpGt    Op = "gt"
	OpGte   Op = "gte"
	OpLike  Op = "like"
	OpILike Op = "ilike"
	OpIn    Op = "in"
	OpIsNil Op = "isnil"
)

// Predicate is one filter clause: column + operator + value.
type Predicate struct {
	Field string
	Op    Op
	Value any
}

// Direction enumerates ascending/descending sort order.
type Direction string

const (
	Asc  Direction = "asc"
	Desc Direction = "desc"
)

// Sort is a single ORDER BY clause.
type Sort struct {
	Field     string
	Direction Direction
}

// Filter combines AND-joined predicates, sorts, and paging.
type Filter struct {
	Predicates []Predicate
	Sorts      []Sort
	Page       int
	Size       int
}

// Where appends an equality predicate.
func (f *Filter) Where(field string, value any) *Filter {
	return f.Add(Predicate{Field: field, Op: OpEq, Value: value})
}

// Add appends an arbitrary predicate.
func (f *Filter) Add(p Predicate) *Filter {
	f.Predicates = append(f.Predicates, p)
	return f
}

// OrderBy appends a sort clause.
func (f *Filter) OrderBy(field string, dir Direction) *Filter {
	f.Sorts = append(f.Sorts, Sort{Field: field, Direction: dir})
	return f
}

// Paged sets the paging window.
func (f *Filter) Paged(page, size int) *Filter {
	f.Page = page
	f.Size = size
	return f
}

// ToSQL renders the filter into a parameterised SQL fragment plus its
// args, suitable for appending to a base "SELECT ... FROM t " query.
// Field names are quoted with double quotes (PostgreSQL identifier).
func (f Filter) ToSQL() (string, []any) {
	var parts []string
	args := make([]any, 0, len(f.Predicates))
	idx := 1
	for _, p := range f.Predicates {
		switch p.Op {
		case OpEq:
			parts = append(parts, fmt.Sprintf(`"%s" = $%d`, p.Field, idx))
			args = append(args, p.Value)
		case OpNe:
			parts = append(parts, fmt.Sprintf(`"%s" <> $%d`, p.Field, idx))
			args = append(args, p.Value)
		case OpLt:
			parts = append(parts, fmt.Sprintf(`"%s" < $%d`, p.Field, idx))
			args = append(args, p.Value)
		case OpLte:
			parts = append(parts, fmt.Sprintf(`"%s" <= $%d`, p.Field, idx))
			args = append(args, p.Value)
		case OpGt:
			parts = append(parts, fmt.Sprintf(`"%s" > $%d`, p.Field, idx))
			args = append(args, p.Value)
		case OpGte:
			parts = append(parts, fmt.Sprintf(`"%s" >= $%d`, p.Field, idx))
			args = append(args, p.Value)
		case OpLike:
			parts = append(parts, fmt.Sprintf(`"%s" LIKE $%d`, p.Field, idx))
			args = append(args, p.Value)
		case OpILike:
			parts = append(parts, fmt.Sprintf(`"%s" ILIKE $%d`, p.Field, idx))
			args = append(args, p.Value)
		case OpIn:
			parts = append(parts, fmt.Sprintf(`"%s" = ANY($%d)`, p.Field, idx))
			args = append(args, p.Value)
		case OpIsNil:
			parts = append(parts, fmt.Sprintf(`"%s" IS NULL`, p.Field))
			idx-- // no arg
		}
		idx++
	}

	var b strings.Builder
	if len(parts) > 0 {
		b.WriteString(" WHERE ")
		b.WriteString(strings.Join(parts, " AND "))
	}
	if len(f.Sorts) > 0 {
		b.WriteString(" ORDER BY ")
		ss := make([]string, 0, len(f.Sorts))
		for _, s := range f.Sorts {
			d := "ASC"
			if s.Direction == Desc {
				d = "DESC"
			}
			ss = append(ss, fmt.Sprintf(`"%s" %s`, s.Field, d))
		}
		b.WriteString(strings.Join(ss, ", "))
	}
	if f.Size > 0 {
		b.WriteString(fmt.Sprintf(" LIMIT %d OFFSET %d", f.Size, f.Page*f.Size))
	}
	return b.String(), args
}
