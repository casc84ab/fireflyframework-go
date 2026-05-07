package utils

import "fmt"

// Try runs fn and recovers from any panic, returning the panic value
// wrapped as an error. Mirrors the Java Try.of and .NET Try.Of helpers.
func Try(fn func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			if e, ok := r.(error); ok {
				err = fmt.Errorf("panic: %w", e)
				return
			}
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return fn()
}

// TryOf runs fn and recovers from any panic, returning the value or
// the panic-as-error.
func TryOf[T any](fn func() (T, error)) (val T, err error) {
	defer func() {
		if r := recover(); r != nil {
			var zero T
			val = zero
			if e, ok := r.(error); ok {
				err = fmt.Errorf("panic: %w", e)
				return
			}
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return fn()
}
