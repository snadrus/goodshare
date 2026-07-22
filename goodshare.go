// GoodShare is a thread-safe shared variable that can be updated by a function.
// Every getter gets exactly the same value.
// For pointers, all getters receive the same pointer. Don't modify the returned value.
// Ex: type T struct { Name string }; g= Create(T{Name: "John"}); g.Get().Name == "John"
// This is safer & faster than mutex-wrapping.

package goodshare

import (
	"sync/atomic"
)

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

// Set updates the value by applying the function to the current value.
// Be careful with pointers, slices, and maps. They are not thread-safe. Copy them if you need to modify them.
func (g *GoodShare[T]) Set(f func(old T) T) {
	for done := false; !done; {
		old := g.item.Load()  // Need the stored pointer for compare
		new := f(*(old.(*T))) // f() needs the unwrapped version
		done = g.item.CompareAndSwap(old, &new)
	}
}
