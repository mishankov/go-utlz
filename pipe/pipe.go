package pipe

type Pipe[T any] struct {
	value T
}

func New[V any](v V) Pipe[V] {
	return Pipe[V]{v}
}

func (p Pipe[V]) Pipe(f func(V) any) Pipe[any] {
	return Pipe[any]{f(p.value)}
}

func (p Pipe[V]) Unwrap() V {
	return p.value
}
