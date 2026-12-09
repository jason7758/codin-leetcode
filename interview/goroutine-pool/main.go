package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// ============ 协程池实现 ============

// Task 任务就是一个无参数函数
type Task func()

// Pool 固定大小协程池
type Pool struct {
	tasks chan Task // 任务队列
	wg    sync.WaitGroup
}

// NewPool 创建 size 个 worker 的协程池
// 注意：make(chan Task) 是无缓冲 channel，Submit 会阻塞直到有 worker 取走任务
func NewPool(size int) *Pool {
	p := &Pool{tasks: make(chan Task)}
	for i := 0; i < size; i++ {
		p.wg.Add(1)
		go p.worker()
	}
	return p
}

// worker 每个 worker 从 channel 取任务执行，channel 关闭则退出
func (p *Pool) worker() {
	defer p.wg.Done()
	for task := range p.tasks {
		task()
	}
}

// Submit 提交任务到队列。无缓冲 channel 会阻塞直到有 worker 就绪
func (p *Pool) Submit(t Task) { p.tasks <- t }

// Stop 关闭任务队列，worker 处理完剩余任务后退出
// 必须在所有 Submit 之后调用，否则向已关闭 channel 发送会 panic
func (p *Pool) Stop() {
	close(p.tasks)
	p.wg.Wait()
}

// ============ 测试 ============

func main() {
	const poolSize = 5   // 协程池大小
	const taskCount = 20 // 总共提交 20 个任务

	var counter int64 // 统计实际执行了多少任务

	pool := NewPool(poolSize)

	start := time.Now()
	for i := 0; i < taskCount; i++ {
		id := i + 1
		pool.Submit(func() {
			fmt.Printf("[任务 %d] 执行中...\n", id)
			time.Sleep(100 * time.Millisecond) // 模拟任务耗时
			fmt.Printf("[任务 %d] 完成\n", id)
			atomic.AddInt64(&counter, 1)
		})
	}

	pool.Stop() // 关闭队列，等所有任务处理完
	elapsed := time.Since(start).Round(time.Millisecond)

	fmt.Println()
	fmt.Printf("协程池大小: %d\n", poolSize)
	fmt.Printf("提交任务数: %d\n", taskCount)
	fmt.Printf("实际执行数: %d\n", counter)
	fmt.Printf("总耗时: %v（理论 ≈ %d / %d × 100ms = %v）\n",
		elapsed, taskCount, poolSize, time.Duration(taskCount/poolSize)*100*time.Millisecond)
	fmt.Printf("是否全部执行: %v\n", counter == taskCount)
}
