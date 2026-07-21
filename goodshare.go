package goodshare

import "sync/atomic"

type GoodShare[T any] struct {
	item atomic.Value
}

func Create[T any](value T) *GoodShare[T] {
	var v atomic.Value
	v.Store(&value)
	return &GoodShare[T]{
		item: v,
	}
}

func (g *GoodShare[T]) Get() T {
	return *(g.item.Load().(*T))
}

func (g *GoodShare[T]) Set(f func(old T) T) {
	var done bool
	for !done {
		old := g.item.Load()
		new := f(*(old.(*T)))
		done = g.item.CompareAndSwap(old, &new)
	}
}
