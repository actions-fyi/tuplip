package tupliplib

import (
	"context"
	"iter"

	"github.com/vladimirvivien/automi"
)

// gathered is an automi source that emits all elements of another stream at once.
type gathered[T any] struct {
	upstream automi.Stream[T]
}

// Stream implements automi.Source.
func (g gathered[T]) Stream(ctx context.Context) iter.Seq2[[]T, error] {
	return func(yield func([]T, error) bool) {
		yield(g.upstream.Collect(ctx))
	}
}

// gather is a stage that collects all elements into a single slice. Contrary to automi.Batch, it is unbounded and
// also emits a slice if there are no elements.
func gather[T any](upstream automi.Stream[T]) automi.Stream[[]T] {
	return automi.From(gathered[T]{upstream})
}
