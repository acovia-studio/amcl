package core

import (
	"context"
	"sync"
	"testing"
)

func TestParallelDoRunsEveryTask(t *testing.T) {
	var mu sync.Mutex
	seen := make([]bool, 50)
	err := parallelDo(context.Background(), len(seen), 8, func(index int) error {
		mu.Lock()
		seen[index] = true
		mu.Unlock()
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for index, ok := range seen {
		if !ok {
			t.Fatalf("task %d was not run", index)
		}
	}
}

func TestParallelDoReturnsContextError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := parallelDo(ctx, 10, 2, func(int) error { return nil }); err == nil {
		t.Fatal("expected context error")
	}
}
