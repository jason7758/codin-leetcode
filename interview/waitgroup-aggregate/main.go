package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// ============ 场景：并行聚合多个数据源的结果 ============

// fetch 模拟从某个数据源拉取数据，耗时各不同
func fetch(id int, delay time.Duration) int {
	time.Sleep(delay)
	return id * 100
}

// ============ 方式一：WaitGroup + 并发写 slice（错误） ============

// 多个 goroutine 同时写同一个 slice → 数据竞争
func fetchAllWrong() {
	ids := []int{1, 2, 3, 4, 5}
	delays := []time.Duration{100, 300, 200, 50, 250}

	var wg sync.WaitGroup
	var results []int

	start := time.Now()
	for i, id := range ids {
		wg.Add(1)
		go func(idx, taskID int) {
			defer wg.Done()
			v := fetch(taskID, delays[idx])
			results = append(results, v) // ❌ 多个 goroutine 同时 append → 数据竞争！
		}(i, id)
	}
	wg.Wait()

	fmt.Printf("[错误方式] %d 个任务, 耗时 %v, 结果=%v\n", len(ids), time.Since(start).Round(time.Millisecond), results)
}

// ============ 方式二：WaitGroup + 预分配 slice 按索引写（正确） ============

func fetchAllByIndex() {
	ids := []int{1, 2, 3, 4, 5}
	delays := []time.Duration{100, 300, 200, 50, 250}

	var wg sync.WaitGroup
	results := make([]int, len(ids)) // ✅ 预分配，每个 goroutine 写自己的索引，互不干扰

	start := time.Now()
	for i, id := range ids {
		wg.Add(1)
		go func(idx, taskID int) {
			defer wg.Done()
			v := fetch(taskID, delays[idx])
			results[idx] = v // ✅ 固定索引写，没有竞争
		}(i, id)
	}
	wg.Wait()

	fmt.Printf("[索引写入] %d 个任务, 耗时 %v, 结果=%v\n", len(ids), time.Since(start).Round(time.Millisecond), results)
}

// ============ 方式三：WaitGroup + Mutex 保护 append（正确但有锁开销） ============

func fetchAllWithMutex() {
	ids := []int{1, 2, 3, 4, 5}
	delays := []time.Duration{100, 300, 200, 50, 250}

	var wg sync.WaitGroup
	var mu sync.Mutex
	var results []int

	start := time.Now()
	for i, id := range ids {
		wg.Add(1)
		go func(idx, taskID int) {
			defer wg.Done()
			v := fetch(taskID, delays[idx])
			mu.Lock()
			results = append(results, v) // ✅ 加锁保护 append
			mu.Unlock()
		}(i, id)
	}
	wg.Wait()

	fmt.Printf("[锁保护append] %d 个任务, 耗时 %v, 结果=%v\n", len(ids), time.Since(start).Round(time.Millisecond), results)
}

// ============ 方式四：WaitGroup + channel 收集结果（Go 风格） ============

func fetchAllWithChannel() {
	ids := []int{1, 2, 3, 4, 5}
	delays := []time.Duration{100, 300, 200, 50, 250}

	var wg sync.WaitGroup
	ch := make(chan int, len(ids)) // 缓冲 channel，容量 = 任务数，让所有 goroutine 能一次性发完

	start := time.Now()
	for i, id := range ids {
		wg.Add(1)
		go func(idx, taskID int) {
			defer wg.Done()
			v := fetch(taskID, delays[idx])
			ch <- v // ✅ 并发写入 channel 是安全的
		}(i, id)
	}

	// 另起 goroutine 等所有任务完成后关闭 channel
	go func() {
		wg.Wait()
		close(ch)
	}()

	// 从 channel 读取所有结果
	var results []int
	for v := range ch {
		results = append(results, v)
	}

	fmt.Printf("[channel收集] %d 个任务, 耗时 %v, 结果=%v\n", len(ids), time.Since(start).Round(time.Millisecond), results)
}

// ============ WaitGroup 常见坑演示 ============

// 错误：把 wg.Add 放在 goroutine 里面
// 可能导致 main 在所有 goroutine 的 Add 执行之前就调用了 Wait，直接返回
func wrongAddInside() {
	var wg sync.WaitGroup
	var count int64

	for i := 0; i < 100; i++ {
		go func() {
			wg.Add(1) // ❌ 错！Add 必须在启动 goroutine 之前
			defer wg.Done()
			atomic.AddInt64(&count, 1)
		}()
	}
	wg.Wait()
	fmt.Printf("[坑1:Add在goroutine内] count=%d (可能 < 100)\n", count)
}

// ============ 主入口 ============

func main() {
	fmt.Println("===== WaitGroup 并行聚合 =====")
	fmt.Println()

	fmt.Println("--- 方式一：错误写法（并发 append）---")
	fetchAllWrong()
	fmt.Println()

	fmt.Println("--- 方式二：正确写法（预分配 + 索引写）---")
	fetchAllByIndex()
	fmt.Println()

	fmt.Println("--- 方式三：正确写法（Mutex + append）---")
	fetchAllWithMutex()
	fmt.Println()

	fmt.Println("--- 方式四：正确写法（channel 收集）---")
	fetchAllWithChannel()
	fmt.Println()

	fmt.Println("===== WaitGroup 常见坑 =====")
	wrongAddInside()
}
