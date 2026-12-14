package core

import (
	"context"
	"sync"
)

// parallelDo runs count indexed tasks with a bounded worker pool. Independent
// network/file work uses this so update and pack checks do not serialize.
func parallelDo(ctx context.Context, count, workers int, fn func(int) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if count <= 0 {
		return nil
	}
	if workers <= 0 {
		workers = 1
	}
	if workers > count {
		workers = count
	}
	jobs := make(chan int)
	var wait sync.WaitGroup
	var mu sync.Mutex
	var firstErr error
	for worker := 0; worker < workers; worker++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			for index := range jobs {
				if err := fn(index); err != nil {
					mu.Lock()
					if firstErr == nil {
						firstErr = err
					}
					mu.Unlock()
				}
			}
		}()
	}
	for index := 0; index < count; index++ {
		select {
		case <-ctx.Done():
			close(jobs)
			wait.Wait()
			return ctx.Err()
		case jobs <- index:
		}
	}
	close(jobs)
	wait.Wait()
	return firstErr
}
