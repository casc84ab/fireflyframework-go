package kernel

// Result is a typed success-or-failure envelope. The Java firefly-common
// OperationResult and .NET OperationResult[T] map cleanly onto this
// generic; the zero value is a failure with a nil error, so always use
// the Ok / Err constructors.
type Result[T any] struct {
	value T
	err   error
	ok    bool
}

// Ok wraps a success value.
func Ok[T any](value T) Result[T] { return Result[T]{value: value, ok: true} }

// Err wraps a failure error. Passing nil produces an Err with the
// generic [ErrFailed] sentinel rather than a deceptive Ok.
func Err[T any](err error) Result[T] {
	if err == nil {
		err = ErrFailed
	}
	return Result[T]{err: err}
}

// FromError returns Ok(value) when err is nil, otherwise Err(err).
func FromError[T any](value T, err error) Result[T] {
	if err != nil {
		return Err[T](err)
	}
	return Ok(value)
}

// IsOk reports whether the result is a success.
func (r Result[T]) IsOk() bool { return r.ok }

// IsErr reports whether the result is a failure.
func (r Result[T]) IsErr() bool { return !r.ok }

// Value returns (value, nil) on success, (zero, err) on failure — the
// canonical Go (T, error) unwrap.
func (r Result[T]) Value() (T, error) {
	if !r.ok {
		var zero T
		return zero, r.err
	}
	return r.value, nil
}

// Get returns the value, or the zero value if the result is a failure.
func (r Result[T]) Get() T { return r.value }

// Err returns the error, or nil if the result is a success.
func (r Result[T]) Error() error { return r.err }

// MustGet returns the value or panics on failure.
func (r Result[T]) MustGet() T {
	if !r.ok {
		panic(r.err)
	}
	return r.value
}

// MapResult transforms the success value via fn. Errors propagate untouched.
func MapResult[T, U any](r Result[T], fn func(T) U) Result[U] {
	if !r.ok {
		return Err[U](r.err)
	}
	return Ok(fn(r.value))
}

// FlatMapResult chains a Result-returning transform.
func FlatMapResult[T, U any](r Result[T], fn func(T) Result[U]) Result[U] {
	if !r.ok {
		return Err[U](r.err)
	}
	return fn(r.value)
}
