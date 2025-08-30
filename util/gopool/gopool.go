package gopool

import (
	"context"
	"fmt"
	"math"
	"sync"
)

// NOTE: defaultPool is the global default pool
var defaultPool Pool

var poolMap sync.Map

func init() {
	defaultPool = NewPool("gopool.DefaultPool", math.MaxInt32, NewConfig())
}

/*
	Go is an alternative to the go keyword, which is able to recover panic.

NOTE:

		gopool.Go(func(arg any)) {
				....
	} (nil)
*/
func Go(f func()) {
	GoWithCtx(context.Background(), f)
}

// GoWithCtx is preferred than Go
func GoWithCtx(ctx context.Context, f func()) {
	defaultPool.GoWithCtx(ctx, f)
}

// SetCap sets the defaultPool's capacity.
// WARNING: It will affect other caller
func SetCap(capacity int32) {
	defaultPool.SetCap(capacity)
}

// SetPanicHandler sets the panic handler for the default pool.
func SetPanicHandler(f func(context.Context, any)) {
	defaultPool.SetPanicHandler(f)
}

// WorkerCount returns the number of global default pool's running workers
func WorkerCount() int32 {
	return defaultPool.WorkerCount()
}

// RegisterPool registers a new pool to the global map.
// NOTE:
// GetPool can be used to get the registered pool by name.
// returns error if the same name is registered.
func RegisterPool(p Pool) error {
	_, loaded := poolMap.LoadOrStore(p.Name(), p)
	if loaded {
		return fmt.Errorf("name: %s already registered", p.Name())
	}
	return nil
}

// GetPool gets the registered pool by name.
// Returns nil if not registered.
func GetPool(name string) Pool {
	p, ok := poolMap.Load(name)
	if !ok {
		return nil
	}
	return p.(Pool)
}
