package data

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type user struct {
	ID   string
	Name string
}

func TestPage(t *testing.T) {
	p := NewPage([]int{1, 2, 3}, 0, 3, 10)
	if p.TotalPages != 4 || p.Number != 0 || p.Size != 3 || p.TotalElements != 10 {
		t.Fatalf("page: %+v", p)
	}
	if Empty[int]().TotalElements != 0 {
		t.Fatal("empty")
	}
}

func TestFilterToSQL(t *testing.T) {
	f := Filter{}
	f.Where("id", 42).
		Add(Predicate{Field: "name", Op: OpILike, Value: "%a%"}).
		OrderBy("created_at", Desc).
		Paged(2, 10)
	q, args := f.ToSQL()
	if !strings.Contains(q, `"id" = $1`) || !strings.Contains(q, `"name" ILIKE $2`) {
		t.Fatalf("predicates: %s", q)
	}
	if !strings.Contains(q, `ORDER BY "created_at" DESC`) {
		t.Fatalf("sort: %s", q)
	}
	if !strings.Contains(q, "LIMIT 10 OFFSET 20") {
		t.Fatalf("paging: %s", q)
	}
	if len(args) != 2 || args[0] != 42 {
		t.Fatalf("args: %v", args)
	}
}

func TestFilterIsNil(t *testing.T) {
	f := Filter{}
	f.Add(Predicate{Field: "deleted_at", Op: OpIsNil}).Where("id", 1)
	q, args := f.ToSQL()
	if !strings.Contains(q, `"deleted_at" IS NULL`) {
		t.Fatalf("isnil: %s", q)
	}
	if !strings.Contains(q, `"id" = $1`) {
		t.Fatalf("idx after isnil: %s", q)
	}
	if len(args) != 1 {
		t.Fatalf("args: %v", args)
	}
}

func TestMemoryRepository(t *testing.T) {
	ctx := context.Background()
	r := NewMemoryRepository[user, string](func(u user) string { return u.ID })
	if _, err := r.FindByID(ctx, "x"); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if _, err := r.Save(ctx, user{ID: "u1", Name: "alice"}); err != nil {
		t.Fatal(err)
	}
	v, err := r.FindByID(ctx, "u1")
	if err != nil || v.Name != "alice" {
		t.Fatalf("got %+v %v", v, err)
	}
	for i := 0; i < 5; i++ {
		_, _ = r.Save(ctx, user{ID: "u" + string(rune('a'+i)), Name: "x"})
	}
	page, err := r.Find(ctx, Filter{Page: 0, Size: 3})
	if err != nil || len(page.Content) != 3 || page.TotalElements != 6 {
		t.Fatalf("page: %+v %v", page, err)
	}
	if err := r.Delete(ctx, "u1"); err != nil {
		t.Fatal(err)
	}
}
