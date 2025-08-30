package gopool

import "sync"

// ObjectPool is a type safe sync.Pool
// WARNING: The ObjectPool is designed for short-lived, reusable objects. It does not guarantee that objects will persist in the pool. Avoid using it for long-term storage.
type ObjectPool[T any] struct {
	pool sync.Pool
}

// NewObjectPool return a ObjectPool with the given newFunc
func NewObjectPool[T any](newFunc func() T) *ObjectPool[T] {
	return &ObjectPool[T]{
		pool: sync.Pool{
			New: func() any {
				return newFunc()
			},
		},
	}
}

// Get return a limited object from ObjectPool
func (o *ObjectPool[T]) Get() T {
	return o.pool.Get().(T)
}

// Put the x into the object pool
func (o *ObjectPool[T]) Put(x T) {
	o.pool.Put(x)
}
