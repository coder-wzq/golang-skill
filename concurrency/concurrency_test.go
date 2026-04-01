package concurrency

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// ============================
// Worker Pool Tests
// ============================

func TestWorkerPool(t *testing.T) {
	wp := NewWorkerPool(3, 10)
	var counter int64

	for i := 0; i < 100; i++ {
		wp.Submit(func() error {
			atomic.AddInt64(&counter, 1)
			time.Sleep(time.Millisecond) // 模拟耗时任务
			return nil
		})
	}
	wp.Wait()

	if counter != 100 {
		t.Errorf("counter = %d, want 100", counter)
	}
}

// ============================
// ErrGroup Tests
// ============================

func TestRunParallel(t *testing.T) {
	var results []int
	var mu sync.Mutex

	err := RunParallel(context.Background(),
		func(ctx context.Context) error {
			time.Sleep(10 * time.Millisecond)
			mu.Lock()
			results = append(results, 1)
			mu.Unlock()
			return nil
		},
		func(ctx context.Context) error {
			mu.Lock()
			results = append(results, 2)
			mu.Unlock()
			return nil
		},
	)

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if len(results) != 2 {
		t.Errorf("results len = %d, want 2", len(results))
	}
}

func TestRunParallelWithError(t *testing.T) {
	err := RunParallel(context.Background(),
		func(ctx context.Context) error {
			return fmt.Errorf("task failed")
		},
		func(ctx context.Context) error {
			time.Sleep(100 * time.Millisecond)
			return nil
		},
	)

	if err == nil {
		t.Error("expected error but got nil")
	}
}

// ============================
// Rate Limiter Tests
// ============================

func TestRateLimiter(t *testing.T) {
	// 10 req/s, burst 1
	rl := NewRateLimiter(10, 1)

	ctx := context.Background()
	start := time.Now()
	for i := 0; i < 3; i++ {
		if err := rl.Wait(ctx); err != nil {
			t.Fatalf("Wait() error: %v", err)
		}
	}
	elapsed := time.Since(start)
	// 3 requests at 10/s, 需要至少 ~200ms
	if elapsed < 150*time.Millisecond {
		t.Errorf("rate limiter too fast: %v", elapsed)
	}
}

// ============================
// SingleFlight Tests
// ============================

func TestSingleFlight(t *testing.T) {
	var sf SingleFlight
	var callCount int64

	const concurrency = 10
	results := make(chan any, concurrency)

	for i := 0; i < concurrency; i++ {
		go func() {
			v, _, _ := sf.Do("key", func() (any, error) {
				atomic.AddInt64(&callCount, 1)
				time.Sleep(50 * time.Millisecond)
				return "result", nil
			})
			results <- v
		}()
	}

	for i := 0; i < concurrency; i++ {
		v := <-results
		if v != "result" {
			t.Errorf("got %v, want 'result'", v)
		}
	}

	// 只应该被调用一次
	if count := atomic.LoadInt64(&callCount); count != 1 {
		t.Errorf("function called %d times, want 1", count)
	}
}

// ============================
// FanOut Tests
// ============================

func TestFanOut(t *testing.T) {
	ctx := context.Background()
	input := make(chan int, 5)
	for i := 1; i <= 5; i++ {
		input <- i
	}
	close(input)

	out := FanOut(ctx, input, 3, func(ctx context.Context, item int) int {
		return item * 10
	})

	results := make(map[int]bool)
	for v := range out {
		results[v] = true
	}

	if len(results) != 5 {
		t.Errorf("got %d results, want 5", len(results))
	}
	for _, expected := range []int{10, 20, 30, 40, 50} {
		if !results[expected] {
			t.Errorf("missing result: %d", expected)
		}
	}
}

// ============================
// WithTimeout Tests
// ============================

func TestWithTimeout(t *testing.T) {
	err := WithTimeout(100*time.Millisecond, func(ctx context.Context) error {
		time.Sleep(10 * time.Millisecond)
		return nil
	})
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	err = WithTimeout(10*time.Millisecond, func(ctx context.Context) error {
		time.Sleep(100 * time.Millisecond)
		return nil
	})
	if err == nil {
		t.Error("expected timeout error")
	}
}
