package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// ============ 手写 sync.Once（双重检查锁）============

type Once struct {
	done uint32     // 标记是否已执行过，用原子操作读写
	m    sync.Mutex // 锁保护真正执行的那段
}

func (o *Once) Do(f func()) {
	// 快路径：用原子读检查，避免每次都加锁
	if atomic.LoadUint32(&o.done) == 1 {
		return
	}
	o.m.Lock()
	defer o.m.Unlock()
	// 慢路径：拿到锁再查一遍，防止多个 goroutine 同时通过了第一次检查
	if o.done == 0 {
		defer atomic.StoreUint32(&o.done, 1) // 执行完后标记
		f()
	}
}

// ============ 测试 ============

func main() {
	var once Once
	var counter int64 // 用来确认 f 只被执行了一次
	var wg sync.WaitGroup

	const goroutines = 1000
	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			once.Do(func() {
				atomic.AddInt64(&counter, 1) // 只有真正执行到的那次才 +1
			})
		}()
	}
	wg.Wait()

	fmt.Printf("启动了 %d 个 goroutine 同时调用 Do\n", goroutines)
	fmt.Printf("f 实际执行了 %d 次\n", counter)
	fmt.Printf("是否只执行一次: %v\n", counter == 1)
}
