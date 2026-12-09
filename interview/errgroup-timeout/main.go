package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// ============ 手写简化版 errgroup ============

// Group 简化版 errgroup：
// 1. 任一 goroutine 返回 error → 立即 cancel context → 其他人感知退出
// 2. 所有 goroutine 执行完后 Wait 返回第一个 error
type Group struct {
	ctx    context.Context    // 带 cancel 的 context
	cancel context.CancelFunc // 用来取消所有 goroutine
	wg     sync.WaitGroup     // 等所有 goroutine 结束

	firstErr error     // 记录第一个出错的（其他的被丢弃）
	errOnce  sync.Once // 保证 firstErr 只被写一次
}

// WithContext 创建一个 Group，外部传一个父 ctx（通常带超时）
func WithContext(ctx context.Context) *Group {
	g := &Group{}
	g.ctx, g.cancel = context.WithCancel(ctx)
	return g
}

// Go 启动一个 goroutine。如果 fn 返回 error，自动 cancel context
func (g *Group) Go(fn func() error) {
	g.wg.Add(1)
	go func() {
		defer g.wg.Done()
		if err := fn(); err != nil {
			// 记录第一个错误
			g.errOnce.Do(func() {
				g.firstErr = err
			})
			// 立即取消 context，让其他 goroutine 退出
			g.cancel()
		}
	}()
}

// Wait 等所有 goroutine 结束，返回第一个 error（没有则 nil）
func (g *Group) Wait() error {
	g.wg.Wait()
	g.cancel() // 防止泄漏
	return g.firstErr
}

// Context 返回带 cancel 的 ctx，传给子 goroutine 用来监听取消
func (g *Group) Context() context.Context {
	return g.ctx
}

// ============ 测试 ============

// 模拟慢任务：执行 cost 时间，支持 ctx 取消
func task(ctx context.Context, id int, cost time.Duration, fail bool) error {
	fmt.Printf("[任务 %d] 开始 (耗时 %v, 预计成功=%v)\n", id, cost, !fail)

	select {
	case <-ctx.Done():
		fmt.Printf("[任务 %d] 被取消: %v\n", id, ctx.Err())
		return ctx.Err()
	case <-time.After(cost):
		if fail {
			fmt.Printf("[任务 %d] 执行失败 ❌\n", id)
			return fmt.Errorf("任务 %d 出错了", id)
		}
		fmt.Printf("[任务 %d] 执行成功 ✅\n", id)
		return nil
	}
}

func main() {
	// ===== 场景 1：全部成功，整体超时 =====
	fmt.Println("===== 场景 1：全部成功（整体超时 2s）=====")
	{
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		g := WithContext(ctx)

		tasks := []struct {
			id   int
			cost time.Duration
			fail bool
		}{
			{1, 300 * time.Millisecond, false},
			{2, 500 * time.Millisecond, false},
			{3, 800 * time.Millisecond, false},
		}

		start := time.Now()
		for _, t := range tasks {
			t := t // 捕获循环变量
			g.Go(func() error {
				return task(g.Context(), t.id, t.cost, t.fail)
			})
		}
		if err := g.Wait(); err != nil {
			fmt.Printf("结果: err=%v\n", err)
		} else {
			fmt.Printf("结果: 全部成功 ✅, 耗时=%v\n", time.Since(start).Round(time.Millisecond))
		}
	}

	// ===== 场景 2：任一失败，全部取消 =====
	fmt.Println("\n===== 场景 2：任务 2 失败，其他被取消 =====")
	{
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()

		g := WithContext(ctx)

		tasks := []struct {
			id   int
			cost time.Duration
			fail bool
		}{
			{1, 500 * time.Millisecond, false}, // 能成功
			{2, 300 * time.Millisecond, true},  // 会失败 → 触发 cancel
			{3, 2 * time.Second, false},        // 会被取消
			{4, 1 * time.Second, false},        // 会被取消
		}

		start := time.Now()
		for _, t := range tasks {
			t := t
			g.Go(func() error {
				return task(g.Context(), t.id, t.cost, t.fail)
			})
		}
		if err := g.Wait(); err != nil {
			fmt.Printf("结果: err=%v, 耗时=%v\n", err, time.Since(start).Round(time.Millisecond))
		}
	}

	// ===== 场景 3：整体先超时 =====
	fmt.Println("\n===== 场景 3：整体先超时（任务 3 会成功，4/5 被整体超时取消）=====")
	{
		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
		defer cancel()

		g := WithContext(ctx)

		tasks := []struct {
			id   int
			cost time.Duration
			fail bool
		}{
			{1, 300 * time.Millisecond, false},
			{2, 500 * time.Millisecond, false},
			{3, 800 * time.Millisecond, false},
			{4, 2 * time.Second, false},
			{5, 3 * time.Second, false},
		}

		start := time.Now()
		for _, t := range tasks {
			t := t
			g.Go(func() error {
				return task(g.Context(), t.id, t.cost, t.fail)
			})
		}
		err := g.Wait()
		fmt.Printf("结果: err=%v, 耗时=%v\n", err, time.Since(start).Round(time.Millisecond))
	}

	// ===== 场景 4：SetLimit 限流（模拟）=====
	fmt.Println("\n===== 场景 4：限流 SetLimit(2) =====")
	{
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		g := WithContext(ctx)

		tasks := []struct {
			id   int
			cost time.Duration
		}{
			{1, 300 * time.Millisecond},
			{2, 300 * time.Millisecond},
			{3, 300 * time.Millisecond},
			{4, 300 * time.Millisecond},
			{5, 300 * time.Millisecond},
		}

		// 用 channel 模拟 SetLimit(2)：同时最多 2 个 goroutine 在跑
		sem := make(chan struct{}, 2)
		var active int64
		var maxActive int64

		start := time.Now()
		for _, t := range tasks {
			t := t
			sem <- struct{}{} // 获取令牌
			g.Go(func() error {
				defer func() { <-sem }() // 释放令牌

				cur := atomic.AddInt64(&active, 1)
				for {
					ma := atomic.LoadInt64(&maxActive)
					if cur <= ma || atomic.CompareAndSwapInt64(&maxActive, ma, cur) {
						break
					}
				}

				err := task(g.Context(), t.id, t.cost, false)
				atomic.AddInt64(&active, -1)
				return err
			})
		}
		if err := g.Wait(); err != nil {
			fmt.Printf("结果: err=%v\n", err)
		}
		fmt.Printf("耗时=%v, 最大并发=%d（应该 ≤ 2）✅\n",
			time.Since(start).Round(time.Millisecond), maxActive)
	}

	// 让 Go 编译器知道 errors 包虽然没直接用但已引入（避免 import unused）
	_ = errors.New
}
