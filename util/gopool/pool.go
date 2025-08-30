package gopool

import (
	"context"
	"sync"
	"sync/atomic"
)

// Pool defines a method set for goroutine pool
type Pool interface {
	// Name return the corrensponding pool name.
	Name() string
	// SetCap sets the goroutine capacity of the pool.
	SetCap(cap int32)
	// Go execute f.
	Go(f func())
	// GoWithCtx: execute f and receive a context.
	GoWithCtx(ctx context.Context, f func())
	// SetPanicHandler sets  the panic handler.
	SetPanicHandler(f func(context.Context, any))
	// WorkerCount return the number of running workers
	WorkerCount() int32
}

var taskPool *ObjectPool[*task]

func init() {
	taskPool = NewObjectPool(newTask)
}

type task struct {
	ctx  context.Context
	f    func()
	next *task
}

func newTask() *task {
	return &task{}
}

func (t *task) reset() {
	t.ctx = nil
	t.f = nil
	t.next = nil
}

func (t *task) Recycle() {
	t.reset()
	taskPool.Put(t)
}

type pool struct {
	// the name of the pool
	name string

	// capacity of the pool, the maximum number of goroutines that actually working
	capacity int32

	// cofig information
	config *Config

	// tasks linked list
	taskHead  *task
	taskTail  *task
	taskLock  sync.Mutex
	taskCount int32

	// Record the number of running workers
	workerCount int32

	// This method will be called when the worker panic
	panicHandler func(context.Context, any)
}

func NewPool(name string, capacity int32, config *Config) Pool {
	p := &pool{
		name:     name,
		capacity: capacity,
		config:   config,
	}
	return p
}

func (p *pool) Name() string {
	return p.name
}

func (p *pool) SetCap(capacity int32) {
	// avoid race condition
	atomic.StoreInt32(&p.capacity, capacity)
}

func (p *pool) Go(f func()) {
	p.GoWithCtx(context.Background(), f)
}

func (p *pool) GoWithCtx(ctx context.Context, f func()) {
	t := taskPool.Get()
	t.ctx = ctx
	t.f = f
	p.taskLock.Lock()
	// linked list add new node
	if p.taskHead == nil {
		p.taskHead = t
		p.taskTail = t
	} else {
		p.taskTail.next = t
		p.taskTail = t
	}

	p.taskLock.Unlock()
	atomic.AddInt32(&p.taskCount, 1)
	// NOTE: There are two conditions are met:
	// 1. the number of taskCount greater than threshold
	// 2. the current number of workers is less than the upper limit p.capacity
	// or there are no workers.
	if (atomic.LoadInt32(&p.taskCount) >= p.config.ScaleThreshold && p.WorkerCount() < atomic.LoadInt32(&p.capacity)) || p.WorkerCount() == 0 {
		p.incWorkerCount()
		w := workerPool.Get()
		w.pool = p
		w.run()
	}
}

func (p *pool) SetPanicHandler(f func(context.Context, any)) {
	p.panicHandler = f
}

func (p *pool) WorkerCount() int32 {
	return atomic.LoadInt32(&p.workerCount)
}

func (p *pool) incWorkerCount() {
	atomic.AddInt32(&p.workerCount, 1)
}

func (p *pool) decWorkerCount() {
	atomic.AddInt32(&p.workerCount, -1)
}
