package data

// Page is the canonical paged-result envelope returned by every Firefly
// list endpoint. Wire-compatible with the Java/.NET ports' Page<T>.
type Page[T any] struct {
	Content       []T   `json:"content"`
	Number        int   `json:"number"`        // zero-based page index
	Size          int   `json:"size"`          // requested page size
	TotalElements int64 `json:"totalElements"` // total across all pages
	TotalPages    int   `json:"totalPages"`
}

// NewPage constructs a Page from raw rows + paging metadata. Computes
// TotalPages from total/size.
func NewPage[T any](content []T, number, size int, total int64) Page[T] {
	if size <= 0 {
		size = 1
	}
	tp := int(total) / size
	if int(total)%size != 0 {
		tp++
	}
	return Page[T]{Content: content, Number: number, Size: size, TotalElements: total, TotalPages: tp}
}

// Empty returns an empty Page[T].
func Empty[T any]() Page[T] { return Page[T]{Content: []T{}} }
