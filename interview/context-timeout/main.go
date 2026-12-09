package main

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// ============ 模拟任务 ============

// workerTask 一个模拟的任务函数，支持 context 取消
func workerTask(ctx context.Context, id int, cost time.Duration) error {
	fmt.Printf("[任务 %d] 开始 (预计耗时 %v)\n", id, cost)

	// 用 select 监听 ctx.Done()，同时做自己的事情（Sleep 模拟）
	select {
	case <-ctx.Done():
		fmt.Printf("[任务 %d] 被取消: %v\n", id, ctx.Err())
		return ctx.Err()
	case <-time.After(cost):
		fmt.Printf("[任务 %d] 完成\n", id)
		return nil
	}
}

// ============ 模式一：所有任务共享同一个超时 context ============

func runAllWithTimeout(timeout time.Duration) {
	fmt.Println("\n===== 模式一：整体超时（一个 context 控制全部）=====")
	start := time.Now()

	// 整个任务组的总超时
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	tasks := []struct {
		id   int
		cost time.Duration
	}{
		{1, 500 * time.Millisecond}, // 快，能完成
		{2, 3 * time.Second},        // 慢，会被取消
		{3, 800 * time.Millisecond}, // 能完成
		{4, 2 * time.Second},        // 会被取消
	}

	var wg sync.WaitGroup
	var doneCount, cancelCount int64

	for _, t := range tasks {
		wg.Add(1)
		go func(id int, cost time.Duration) {
			defer wg.Done()
			err := workerTask(ctx, id, cost)
			if err != nil {
				atomic.AddInt64(&cancelCount, 1)
			} else {
				atomic.AddInt64(&doneCount, 1)
			}
		}(t.id, t.cost)
	}

	wg.Wait()
	fmt.Printf("总耗时: %v (超时设为 %v)\n", time.Since(start).Round(time.Millisecond), timeout)
	fmt.Printf("完成: %d, 被取消: %d\n", doneCount, cancelCount)
}

// ============ 模式二：每个任务有独立超时 + 主 context 控制整体 ============

func runPerTaskTimeout(totalTimeout, perTaskTimeout time.Duration) {
	fmt.Println("\n===== 模式二：每个任务独立超时 + 整体超时 =====")
	start := time.Now()

	// 整体超时 ctx（比如上游 RPC 只给了我们 2s）
	mainCtx, cancelMain := context.WithTimeout(context.Background(), totalTimeout)
	defer cancelMain()

	tasks := []struct {
		id   int
		cost time.Duration
	}{
		{1, 1 * time.Second},        // 会被自己的 500ms 超时取消
		{2, 200 * time.Millisecond}, // 能完成
		{3, 100 * time.Millisecond}, // 能完成
		{4, 300 * time.Millisecond}, // 能完成
	}

	var wg sync.WaitGroup
	var doneCount, cancelCount int64

	for _, t := range tasks {
		wg.Add(1)

		// 每个任务：用 mainCtx 作为父 context，再套一层独立超时
		taskCtx, cancelTask := context.WithTimeout(mainCtx, perTaskTimeout)

		go func(id int, cost time.Duration) {
			defer wg.Done()
			defer cancelTask() // 任务结束后及时释放资源

			// 监听 taskCtx（被自己超时或整体取消）和 mainCtx
			select {
			case err := <-runTask(taskCtx, id, cost):
				if err != nil {
					atomic.AddInt64(&cancelCount, 1)
				} else {
					atomic.AddInt64(&doneCount, 1)
				}
			case <-mainCtx.Done():
				fmt.Printf("[任务 %d] 整体超时: %v\n", id, mainCtx.Err())
				atomic.AddInt64(&cancelCount, 1)
			}
		}(t.id, t.cost)
	}

	wg.Wait()
	fmt.Printf("总耗时: %v (整体 %v, 单任务 %v)\n",
		time.Since(start).Round(time.Millisecond), totalTimeout, perTaskTimeout)
	fmt.Printf("完成: %d, 被取消: %d\n", doneCount, cancelCount)
}

// runTask 把任务执行包装成 channel，方便 select
func runTask(ctx context.Context, id int, cost time.Duration) <-chan error {
	ch := make(chan error, 1)
	go func() {
		ch <- workerTask(ctx, id, cost)
	}()
	return ch
}

// ============ 模式三：errgroup 版（生产级首选）============

func runWithErrGroupAndTimeout(timeout time.Duration) {
	fmt.Println("\n===== 模式三：errgroup + context（生产推荐）=====")
	start := time.Now()

	// 这里为了演示不用 errgroup 包，自己实现一个简化版
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	tasks := []struct {
		id   int
		cost time.Duration
	}{
		{1, 400 * time.Millisecond}, // 能完成
		{2, 500 * time.Millisecond}, // 能完成
		{3, 1 * time.Second},        // 会被整体超时取消
	}

	type result struct {
		id  int
		err error
	}
	resultCh := make(chan result, len(tasks))

	var wg sync.WaitGroup
	for _, t := range tasks {
		wg.Add(1)
		go func(id int, cost time.Duration) {
			defer wg.Done()

			// 自己的执行 channel
			done := make(chan error, 1)
			go func() {
				done <- workerTask(ctx, id, cost)
			}()

			select {
			case err := <-done:
				resultCh <- result{id, err}
			case <-ctx.Done():
				resultCh <- result{id, ctx.Err()}
			}
		}(t.id, t.cost)
	}

	// 所有任务都结束后关闭 resultCh
	go func() {
		wg.Wait()
		close(resultCh)
	}()

	// 收集结果
	for r := range resultCh {
		if r.err != nil {
			fmt.Printf("[结果] 任务 %d: 失败(%v)\n", r.id, r.err)
		} else {
			fmt.Printf("[结果] 任务 %d: 成功\n", r.id)
		}
	}

	fmt.Printf("总耗时: %v\n", time.Since(start).Round(time.Millisecond))
}

// ============ 主入口 ============

func main() {
	runAllWithTimeout(1500 * time.Millisecond)
	runPerTaskTimeout(3*time.Second, 500*time.Millisecond)
	runWithErrGroupAndTimeout(1 * time.Second)
}
