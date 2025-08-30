package gopool

import (
	"fmt"
	"runtime/debug"
	"sync/atomic"

	"github.com/storious/gopkg/util/logger"
)

var workerPool *ObjectPool[*Worker]

func init() {
	workerPool = NewObjectPool(newWorker)
}

type Worker struct {
	pool *pool
}

func newWorker() *Worker {
	return &Worker{}
}

func (w *Worker) run() {
	go func() {
		for {
			var t *task
			w.pool.taskLock.Lock()

			// NOTE: linked list remove node
			if w.pool.taskHead != nil {
				t = w.pool.taskHead
				w.pool.taskHead = w.pool.taskHead.next
				atomic.AddInt32(&w.pool.taskCount, -1)
			}

			// NOTE: if there is no task, exit
			if t == nil {
				w.close()
				w.pool.taskLock.Unlock()
				w.Recycle()
				return
			}
			w.pool.taskLock.Unlock()
			func() {
				defer func() {
					if r := recover(); r != nil {
						if w.pool.panicHandler != nil {
							w.pool.panicHandler(t.ctx, r)
						} else {
							msg := fmt.Sprintf("GOPOOL: panic in pool: %s: %v: %s", w.pool.name, r, debug.Stack())
							logger.CtxErrorf(t.ctx, msg)
						}
					}
				}()
				t.f()
			}()
			t.Recycle()
		}
	}()
}

func (w *Worker) close() {
	w.pool.decWorkerCount()
}

func (w *Worker) reset() {
	w.pool = nil
}

func (w *Worker) Recycle() {
	w.reset()
	workerPool.Put(w)
}
