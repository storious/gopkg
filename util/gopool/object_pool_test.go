package gopool

import (
	"math/rand"
	"sync"
	"testing"

	"github.com/storious/gopkg/util/assert"
)

func TestObjectPool(t *testing.T) {
	stringPool := NewObjectPool(func() *string {
		s := "default"
		return &s
	})

	s1 := stringPool.Get()
	assert.Assert(t, *s1 == "default", "get s1 =", *s1, ", want default")
	*s1 = "hello"
	stringPool.Put(s1)

	s2 := stringPool.Get()
	assert.Assert(t, *s2 == "hello", "get s2 =", *s2, ", want hello")
}

func TestObjectPoolConcurrency(t *testing.T) {
	pool := NewObjectPool(func() *int {
		n := -1
		return &n
	})

	var wg sync.WaitGroup
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			obj := pool.Get()
			*obj = rand.Intn(100)
			pool.Put(obj)
		}()
	}
	wg.Wait()

	// verify if the objects in the pool are reused.
	obj := pool.Get()
	assert.Assert(t, *obj >= 0 && *obj < 100, "expected value in range")
}
