package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// ============ 方式一：互斥锁 ============

type MutexCounter struct {
	mu    sync.Mutex
	value int
}

func (c *MutexCounter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.value++
}

func (c *MutexCounter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.value
}

// ============ 方式二：原子操作 ============

type AtomicCounter struct {
	value int64
}

func (c *AtomicCounter) Inc()         { atomic.AddInt64(&c.value, 1) }
func (c *AtomicCounter) Value() int64 { return atomic.LoadInt64(&c.value) }

// ============ 方式三：单 goroutine + channel ============

// ChannelCounter 启动一个 goroutine 独占计数，外部通过 channel 发命令
type ChannelCounter struct {
	incCh   chan struct{} // 累加命令
	valueCh chan int      // 读值命令
	done    chan struct{} // 停止信号
}

func NewChannelCounter() *ChannelCounter {
	c := &ChannelCounter{
		incCh:   make(chan struct{}),
		valueCh: make(chan int),
		done:    make(chan struct{}),
	}
	// 启动独占 goroutine，所有对 value 的操作串行化
	go func() {
		var value int
		for {
			select {
			case <-c.incCh:
				value++
			case c.valueCh <- value:
				// 把当前值发出去
			case <-c.done:
				return
			}
		}
	}()
	return c
}

func (c *ChannelCounter) Inc() {
	c.incCh <- struct{}{} // 发累加命令，一定会被那个独占 goroutine 串行处理
}

func (c *ChannelCounter) Value() int {
	return <-c.valueCh // 等独占 goroutine 把值发回来
}

func (c *ChannelCounter) Close() {
	close(c.done)
}

// ============ 反面教材：不加锁（会错） ============

// ============ 测试 ============

func main() {
	const goroutines = 1000
	const increments = 100

	fmt.Println("===== 方式一：互斥锁 =====")
	var wg1 sync.WaitGroup
	mc := &MutexCounter{}
	wg1.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg1.Done()
			for j := 0; j < increments; j++ {
				mc.Inc()
			}
		}()
	}
	wg1.Wait()
	fmt.Printf("期望=%d, 实际=%d, 是否正确=%v\n",
		goroutines*increments, mc.Value(), mc.Value() == goroutines*increments)

	fmt.Println("\n===== 方式二：原子操作 =====")
	var wg2 sync.WaitGroup
	ac := &AtomicCounter{}
	wg2.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg2.Done()
			for j := 0; j < increments; j++ {
				ac.Inc()
			}
		}()
	}
	wg2.Wait()
	fmt.Printf("期望=%d, 实际=%d, 是否正确=%v\n",
		goroutines*increments, ac.Value(), ac.Value() == int64(goroutines*increments))

	fmt.Println("\n===== 方式三：单 goroutine + channel =====")
	cc := NewChannelCounter()
	defer cc.Close()
	var wg3 sync.WaitGroup
	wg3.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg3.Done()
			for j := 0; j < increments; j++ {
				cc.Inc()
			}
		}()
	}
	wg3.Wait()
	fmt.Printf("期望=%d, 实际=%d, 是否正确=%v\n",
		goroutines*increments, cc.Value(), cc.Value() == goroutines*increments)

	fmt.Println("\n===== 反面教材：不加锁 =====")
	var wrongValue int
	var wg4 sync.WaitGroup
	wg4.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg4.Done()
			for j := 0; j < increments; j++ {
				wrongValue++
			}
		}()
	}
	wg4.Wait()
	fmt.Printf("期望=%d, 实际=%d, 是否正确=%v\n",
		goroutines*increments, wrongValue, wrongValue == goroutines*increments)
}
