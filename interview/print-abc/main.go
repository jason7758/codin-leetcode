package main

import (
	"fmt"
	"sync"
)

func main() {
	chars := []string{"A", "B", "C"}
	n := len(chars)
	rounds := 3 // 打印轮数

	chans := make([]chan struct{}, n)
	for i := range chans {
		chans[i] = make(chan struct{})
	}

	done := make(chan struct{}) // 通知所有 goroutine 退出最后一轮等待

	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func(id int) {
			defer wg.Done()
			for j := 0; j < rounds; j++ {
				// 最后一轮特殊处理：如果轮到自己但没人会再来通知了，
				// 需要从 done 或 chans 二选一收到信号
				select {
				case <-chans[id]:
				case <-done:
					// done 先到说明已经结束了，直接退出
					return
				}
				fmt.Print(chars[id])
				if j < rounds-1 { // 最后一轮不再通知，避免死锁
					chans[(id+1)%n] <- struct{}{}
				} else if id == n-1 {
					// 最后一个 goroutine 打完最后一轮，广播 done 让其他人退出
					close(done)
				}
			}
		}(i)
	}

	chans[0] <- struct{}{} // 启动
	wg.Wait()
	fmt.Println()
}
