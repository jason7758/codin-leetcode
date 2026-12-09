package main

import (
	"fmt"
	"sync"
	"time"
)

// Task 一个模拟任务
type Task struct {
	ID   int
	Cost time.Duration // 每个任务的耗时
}

// process 模拟任务处理
func process(t Task) {
	fmt.Printf("[任务 %d] 开始执行，耗时 %v\n", t.ID, t.Cost)
	time.Sleep(t.Cost)
	fmt.Printf("[任务 %d] 执行完成\n", t.ID)
}

func main() {
	const maxConcurrent = 5 // 最多允许 5 个并发
	const totalTasks = 20   // 总共 20 个任务

	// 生成 20 个任务，每个耗时 500ms
	tasks := make([]Task, totalTasks)
	for i := 0; i < totalTasks; i++ {
		tasks[i] = Task{ID: i + 1, Cost: 500 * time.Millisecond}
	}

	// ========== 方式一：channel 信号量 ==========
	fmt.Println("===== channel 信号量（限制 5 并发）=====")
	start := time.Now()

	sem := make(chan struct{}, maxConcurrent) // 容量 = 最大并发数
	var wg sync.WaitGroup

	for _, task := range tasks {
		wg.Add(1)
		sem <- struct{}{} // 获取令牌。缓冲满了就阻塞，等待某个 goroutine 释放
		go func(t Task) {
			defer wg.Done()
			defer func() { <-sem }() // 释放令牌，让下一个等待者进来
			process(t)
		}(task)
	}
	wg.Wait()

	elapsed := time.Since(start).Round(time.Millisecond)
	fmt.Printf("20 个任务，限制 5 并发，总耗时: %v（理论上 ≈ 20/5 × 500ms = 2s）\n", elapsed)
	fmt.Println()

	// ========== 方式二：不加限制（对比） ==========
	fmt.Println("===== 无限制（全部并发，对比用）=====")
	start2 := time.Now()
	var wg2 sync.WaitGroup
	for _, task := range tasks {
		wg2.Add(1)
		go func(t Task) {
			defer wg2.Done()
			process(t)
		}(task)
	}
	wg2.Wait()
	elapsed2 := time.Since(start2).Round(time.Millisecond)
	fmt.Printf("20 个任务，全部并发，总耗时: %v（理论上 ≈ 500ms）\n", elapsed2)
}
