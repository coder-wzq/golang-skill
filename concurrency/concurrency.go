// Package concurrency 提供 Go 并发编程常用模式。
// 包含：
//   1. WorkerPool — 固定协程池，控制并发数
//   2. ErrGroup — 带错误传播的并发执行
//   3. RateLimiter — 基于 x/time 的令牌桶限流
//   4. SingleFlight — 合并重复请求（使用 x/sync/singleflight）
//   5. FanOut/FanIn — 扇出扇入模式
//   6. Pipeline — 流水线模式
//   7. Context 取消传播最佳实践
//
// 第三方库：golang.org/x/sync, golang.org/x/time
package concurrency

import (
	"context"
	"fmt"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"
	"golang.org/x/sync/semaphore"
	"golang.org/x/sync/singleflight"
	"golang.org/x/time/rate"
)

// ============================
// 1. Worker Pool (固定协程池)
// ============================

// Task 表示一个可执行的任务
type Task func() error

// WorkerPool 固定大小的协程池
type WorkerPool struct {
	workers   int
	taskCh    chan Task
	wg        sync.WaitGroup
	ctx       context.Context
	cancel    context.CancelFunc
	closeOnce sync.Once
}

// NewWorkerPool 创建协程池
// workers: 并发数, queueSize: 任务队列大小
func NewWorkerPool(workers, queueSize int) *WorkerPool {
	ctx, cancel := context.WithCancel(context.Background())
	wp := &WorkerPool{
		workers: workers,
		taskCh:  make(chan Task, queueSize),
		ctx:     ctx,
		cancel:  cancel,
	}
	wp.start()
	return wp
}

func (wp *WorkerPool) start() {
	for i := 0; i < wp.workers; i++ {
		wp.wg.Add(1)
		go func(id int) {
			defer wp.wg.Done()
			for {
				select {
				case <-wp.ctx.Done():
					return
				case task, ok := <-wp.taskCh:
					if !ok {
						return
					}
					if err := task(); err != nil {
						// 生产环境应通过回调或 channel 收集错误
						fmt.Printf("[Worker %d] error: %v\n", id, err)
					}
				}
			}
		}(i)
	}
}

// Submit 提交任务（非阻塞，队列满时阻塞）
func (wp *WorkerPool) Submit(task Task) {
	select {
	case <-wp.ctx.Done():
		return
	case wp.taskCh <- task:
	}
}

// Wait 等待所有任务完成并关闭
func (wp *WorkerPool) Wait() {
	wp.closeOnce.Do(func() {
		close(wp.taskCh)
	})
	wp.wg.Wait()
	wp.cancel()
}

// ============================
// 2. ErrGroup — 并发执行 + 错误传播
// ============================

// RunParallel 使用 errgroup 并发执行多个函数
// 任一函数返回错误时，其余被取消
func RunParallel(ctx context.Context, fns ...func(context.Context) error) error {
	g, ctx := errgroup.WithContext(ctx)
	for _, fn := range fns {
		fn := fn // 闭包捕获
		g.Go(func() error {
			return fn(ctx)
		})
	}
	return g.Wait()
}

// RunParallelWithLimit 带并发限制的 errgroup
// Go 1.21+ errgroup 提供 SetLimit，这里用 semaphore 兼容更低版本
func RunParallelWithLimit(ctx context.Context, limit int, fns ...func(context.Context) error) error {
	g, ctx := errgroup.WithContext(ctx)
	sem := semaphore.NewWeighted(int64(limit))

	for _, fn := range fns {
		fn := fn
		g.Go(func() error {
			if err := sem.Acquire(ctx, 1); err != nil {
				return err
			}
			defer sem.Release(1)
			return fn(ctx)
		})
	}
	return g.Wait()
}

// ============================
// 3. Rate Limiter — 令牌桶限流
// ============================

// RateLimiter 基于 golang.org/x/time/rate 的限流器
type RateLimiter struct {
	limiter *rate.Limiter
}

// NewRateLimiter 创建限流器
// r: 每秒产生的令牌数, b: 桶容量（突发上限）
func NewRateLimiter(r float64, b int) *RateLimiter {
	return &RateLimiter{
		limiter: rate.NewLimiter(rate.Limit(r), b),
	}
}

// Wait 等待获取一个令牌（阻塞直到有令牌或 ctx 取消）
func (rl *RateLimiter) Wait(ctx context.Context) error {
	return rl.limiter.Wait(ctx)
}

// Allow 非阻塞尝试获取令牌
func (rl *RateLimiter) Allow() bool {
	return rl.limiter.Allow()
}

// Reserve 预留一个令牌，返回等待时间
func (rl *RateLimiter) Reserve() *rate.Reservation {
	return rl.limiter.Reserve()
}

// ============================
// 4. SingleFlight — 合并重复请求
// ============================

// SingleFlight 合并对相同 key 的并发调用，只执行一次
type SingleFlight struct {
	g singleflight.Group
}

// Do 执行函数，相同 key 的并发调用只执行一次，其余等待结果
func (sf *SingleFlight) Do(key string, fn func() (any, error)) (any, error, bool) {
	return sf.g.Do(key, fn)
}

// ============================
// 5. FanOut / FanIn — 扇出扇入
// ============================

// FanOut 将一个 input channel 分发给 n 个 worker 处理
// 返回 n 个 output channel 的合并结果
func FanOut[T any, R any](
	ctx context.Context,
	input <-chan T,
	workers int,
	process func(ctx context.Context, item T) R,
) <-chan R {
	out := make(chan R)
	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for item := range input {
				select {
				case <-ctx.Done():
					return
				case out <- process(ctx, item):
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

// ============================
// 6. Pipeline — 流水线模式
// ============================

// Stage 表示流水线的一个阶段
type Stage[T any] func(ctx context.Context, in <-chan T) <-chan T

// Pipeline 串联多个处理阶段
func Pipeline[T any](ctx context.Context, source <-chan T, stages ...Stage[T]) <-chan T {
	current := source
	for _, stage := range stages {
		current = stage(ctx, current)
	}
	return current
}

// ============================
// 7. WithTimeout — Context 超时最佳实践
// ============================

// WithTimeout 执行带超时的函数，返回错误
func WithTimeout(timeout time.Duration, fn func(ctx context.Context) error) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return fn(ctx)
}

// ============================
// 8. Broadcast — 条件广播
// ============================

// Broadcaster 支持一对多通知
type Broadcaster struct {
	mu      sync.Mutex
	subs    []chan struct{}
	closed  bool
}

// NewBroadcaster 创建广播器
func NewBroadcaster() *Broadcaster {
	return &Broadcaster{}
}

// Subscribe 订阅通知，返回 channel
func (b *Broadcaster) Subscribe() <-chan struct{} {
	b.mu.Lock()
	defer b.mu.Unlock()
	ch := make(chan struct{}, 1)
	b.subs = append(b.subs, ch)
	return ch
}

// Broadcast 向所有订阅者发送通知
func (b *Broadcaster) Broadcast() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return
	}
	for _, ch := range b.subs {
		select {
		case ch <- struct{}{}:
		default: // 非阻塞，跳过未消费的
		}
	}
}

// Close 关闭广播器
func (b *Broadcaster) Close() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.closed = true
	for _, ch := range b.subs {
		close(ch)
	}
}
