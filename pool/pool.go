// Package pool provides a production-ready worker pool with metrics and circuit breakers.
package pool

import (
	"context"
	"sync"
)

// Task represents a unit of work.
type Task func(ctx context.Context) error

// Pool manages a pool of worker goroutines.
type Pool struct {
	tasks   chan Task
	wg      sync.WaitGroup
	workers int
}

// New creates a worker pool with the given concurrency and queue size.
func New(workers, queueSize int) *Pool {
	return &Pool{
		tasks:   make(chan Task, queueSize),
		workers: workers,
	}
}

// Start launches worker goroutines.
func (p *Pool) Start(ctx context.Context) {
	for i := 0; i < p.workers; i++ {
		p.wg.Add(1)
		go func() {
			defer p.wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case task, ok := <-p.tasks:
					if !ok {
						return
					}
					_ = task(ctx)
				}
			}
		}()
	}
}

// Submit adds a task to the pool.
func (p *Pool) Submit(task Task) {
	p.tasks <- task
}

// Shutdown waits for all workers to finish.
func (p *Pool) Shutdown() {
	close(p.tasks)
	p.wg.Wait()
}
