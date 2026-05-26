package main

import (
	"fmt"
	"sync"
)

// Pool is a minimal worker pool that runs a fixed number of goroutines
// to execute submitted tasks concurrently.
type Pool[T any] struct {
	tasks chan func() T
	rets  chan T
	wg    sync.WaitGroup
}

// New creates a new Pool with the specified number of workers.
// Each worker runs in its own goroutine, pulling tasks from the internal
// channel until it is closed.
func NewPool[T any](numWorkers int) *Pool[T] {
	p := &Pool[T]{
		tasks: make(chan func() T),
		rets:  make(chan T),
	}
	for i := 0; i < numWorkers; i++ {
		go p.worker()
	}
	return p
}

// worker processes tasks from the channel. It exits when the channel is closed.
func (p *Pool[T]) worker() {
	for task := range p.tasks {
		p.rets <- task()
		p.wg.Done() // mark the task as complete
	}
}

// Submit adds a task to the pool. It blocks if no worker is ready to receive.
// Submit must not be called after Close.
func (p *Pool[T]) Submit(task func() T) {
	p.wg.Add(1) // count the task before sending to avoid races with Done()
	p.tasks <- task
}

// Close closes the task channel, causing workers to exit after consuming
// all pending tasks. No more tasks may be submitted after Close.
func (p *Pool[T]) Close() {
	close(p.tasks)
	go func() {
		p.wg.Wait()   // wait for all tasks to finish
		close(p.rets) // then close the results channel
	}()
}

// ----- example usage -----
func main() {
	pool := NewPool[int](24) // 24 concurrent workers
	go func() {
		for res := range pool.rets {
			fmt.Println(res)
		}
	}()
	for i := 0; i < 100; i++ {
		for j := 0; j < 100; j++ {
			pool.Submit(func() int {
				return i + j
			})
		}
	}
	pool.Close() // signal no more tasks
	fmt.Println("All tasks completed.")
}
