package main

import (
	"fmt"
	"sync"
	"time"
)

// ============ fan-in：合并多个 channel ============

// fanIn 把多个输入 channel 的数据合并到一个输出 channel
// 原理：为每个输入 ch 起一个 goroutine 负责转发；所有输入都关了再关 out
func fanIn(chs ...<-chan int) <-chan int {
	out := make(chan int)
	var wg sync.WaitGroup

	for _, ch := range chs {
		wg.Add(1)
		go func(c <-chan int) {
			defer wg.Done()
			for v := range c {
				out <- v
			}
		}(ch)
	}

	// 等所有转发 goroutine 都退出（意味着所有输入 ch 都关了），再关 out
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}

// ============ 配套：生成数据的 channel ============

// producer 模拟一个生产者，生成 n 个数后关闭 channel
func producer(id, n int, delay time.Duration) <-chan int {
	ch := make(chan int)
	go func() {
		for i := 0; i < n; i++ {
			time.Sleep(delay) // 模拟生产耗时
			ch <- id*100 + i  // 用 id*100 区分不同生产者的数据
		}
		close(ch)
	}()
	return ch
}

// ============ 测试 ============

func main() {
	// 3 个生产者，每个生成 5 个数据，但速度不一样
	ch1 := producer(1, 5, 200*time.Millisecond) // 慢：200ms 一个
	ch2 := producer(2, 5, 100*time.Millisecond) // 中：100ms 一个
	ch3 := producer(3, 5, 50*time.Millisecond)  // 快：50ms 一个

	fmt.Println("===== fan-in 合并 3 个 channel =====")
	fmt.Println("ch1 慢 (200ms), ch2 中 (100ms), ch3 快 (50ms)")
	fmt.Println()

	start := time.Now()
	merged := fanIn(ch1, ch2, ch3)

	// 从合并后的 channel 读取所有数据
	total := 0
	for v := range merged {
		fmt.Printf("收到 %d（来自 ch%d）\n", v, v/100)
		total++
	}

	elapsed := time.Since(start).Round(time.Millisecond)
	fmt.Println()
	fmt.Printf("总共收到 %d 个（预期 15）\n", total)
	fmt.Printf("总耗时: %v（取决于最慢的 ch1 ≈ 5 × 200ms = 1s）\n", elapsed)
	fmt.Printf("是否全部收到: %v\n", total == 15)
}
