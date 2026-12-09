package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// ============ 手写 singleflight ============

type call struct {
	wg  sync.WaitGroup
	val interface{}
	err error
}

type Group struct {
	mu sync.Mutex
	m  map[string]*call
}

func (g *Group) Do(key string, fn func() (interface{}, error)) (interface{}, error) {
	g.mu.Lock()
	if g.m == nil {
		g.m = make(map[string]*call)
	}
	if c, ok := g.m[key]; ok { // 已有请求在进行
		g.mu.Unlock()
		c.wg.Wait() // 等待结果
		return c.val, c.err
	}
	c := new(call)
	c.wg.Add(1)
	g.m[key] = c
	g.mu.Unlock()

	c.val, c.err = fn() // 只有一个 goroutine 执行
	c.wg.Done()

	g.mu.Lock()
	delete(g.m, key)
	g.mu.Unlock()
	return c.val, c.err
}

// ============ 测试 ============

// 模拟查 DB：耗时 500ms
func slowQuery(key string) (interface{}, error) {
	time.Sleep(500 * time.Millisecond)
	return fmt.Sprintf("DB结果(%s)", key), nil
}

func main() {
	var g Group
	var dbCalls int64 // 记录真正查 DB 的次数

	const goroutines = 50 // 50 个 goroutine 同时请求同一个 key
	const key = "user_123"

	var wg sync.WaitGroup
	start := time.Now()
	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			val, err := g.Do(key, func() (interface{}, error) {
				atomic.AddInt64(&dbCalls, 1) // 真正进入 DB 才计数
				return slowQuery(key)
			})
			fmt.Printf("[结果] %v, err=%v\n", val, err)
		}()
	}
	wg.Wait()
	elapsed := time.Since(start)

	fmt.Println()
	fmt.Printf("启动了 %d 个 goroutine 并发请求同一个 key\n", goroutines)
	fmt.Printf("真正查 DB 的次数: %d （应该是 1）\n", dbCalls)
	fmt.Printf("是否只查了一次 DB: %v\n", dbCalls == 1)
	fmt.Printf("总耗时: %v （应该略大于 500ms，因为只真正查一次）\n", elapsed.Round(time.Millisecond))
}
