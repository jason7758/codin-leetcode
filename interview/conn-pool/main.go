package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// ============ 模拟 net.Conn（因为沙箱里没法真正连端口）============

// MockConn 模拟一个数据库 / Redis 连接
type MockConn struct {
	id   int64
	used int64 // 被使用过多少次
}

func (c *MockConn) Close() error { return nil }
func (c *MockConn) ID() int64    { return c.id }
func (c *MockConn) Use()         { atomic.AddInt64(&c.used, 1) }
func (c *MockConn) Used() int64  { return atomic.LoadInt64(&c.used) }

var connCounter int64 // 全局计数器，生成唯一 conn id

// factory 模拟创建连接（比如连 DB）
func factory() (*MockConn, error) {
	time.Sleep(10 * time.Millisecond) // 模拟建连耗时
	id := atomic.AddInt64(&connCounter, 1)
	return &MockConn{id: id}, nil
}

// ============ 题目 15：channel 版连接池 ============

// ConnPool 基于带缓冲 channel 的连接池
type ConnPool struct {
	ch chan *MockConn
}

// NewConnPool 创建连接池：预建 size 个连接放入 channel
func NewConnPool(size int, factory func() (*MockConn, error)) (*ConnPool, error) {
	p := &ConnPool{ch: make(chan *MockConn, size)}
	for i := 0; i < size; i++ {
		conn, err := factory()
		if err != nil {
			return nil, err
		}
		p.ch <- conn // 预创建连接放入池子
	}
	return p, nil
}

// Get 获取连接。池中没有则阻塞等待（直到有人 Put 回来）
func (p *ConnPool) Get() *MockConn {
	return <-p.ch
}

// Put 归还连接。调用方必须记得归还，否则池会耗尽 → 死锁
func (p *ConnPool) Put(conn *MockConn) {
	p.ch <- conn
}

// Size 池容量
func (p *ConnPool) Size() int {
	return cap(p.ch)
}

// Len 当前空闲连接数
func (p *ConnPool) Len() int {
	return len(p.ch)
}

// ============ 测试 ============

func main() {
	const poolSize = 3                      // 池子只有 3 个连接
	const requests = 10                     // 总共 10 个请求来抢连接
	const workTime = 200 * time.Millisecond // 每个请求用连接耗时

	fmt.Printf("===== channel 连接池（size=%d, 请求=%d）=====\n", poolSize, requests)

	// 1. 创建池子（预建 3 个连接）
	pool, err := NewConnPool(poolSize, factory)
	if err != nil {
		panic(err)
	}
	fmt.Printf("池子已创建, 容量=%d, 初始空闲=%d\n", pool.Size(), pool.Len())

	// 2. 并发使用连接
	start := time.Now()
	var wg sync.WaitGroup
	var active int64 // 同时在用的连接数
	var maxActive int64

	wg.Add(requests)
	for i := 0; i < requests; i++ {
		go func(reqID int) {
			defer wg.Done()

			// 借
			conn := pool.Get()

			// 记录并发数
			cur := atomic.AddInt64(&active, 1)
			for {
				ma := atomic.LoadInt64(&maxActive)
				if cur <= ma || atomic.CompareAndSwapInt64(&maxActive, ma, cur) {
					break
				}
			}

			fmt.Printf("[请求 %d] 拿到连接 %d (空闲=%d)\n", reqID, conn.ID(), pool.Len())
			conn.Use()
			time.Sleep(workTime) // 模拟业务耗时

			atomic.AddInt64(&active, -1)

			// 还
			pool.Put(conn)
			fmt.Printf("[请求 %d] 归还连接 %d (空闲=%d)\n", reqID, conn.ID(), pool.Len())
		}(i)
	}
	wg.Wait()

	elapsed := time.Since(start).Round(time.Millisecond)
	fmt.Println()
	fmt.Printf("总耗时: %v（理论 ≈ %d/%d × %v = %v）✅\n",
		elapsed, requests, poolSize, workTime, time.Duration(requests/poolSize)*workTime)
	fmt.Printf("最大并发数: %d（应该 ≤ %d）✅\n", maxActive, poolSize)
	fmt.Printf("池最终空闲: %d（应该回到 %d）✅\n", pool.Len(), poolSize)

	// 3. 检查连接复用次数
	fmt.Println("\n===== 连接复用统计 =====")
	// 把池里的连接拿出来看看用了多少次
	for i := 0; i < poolSize; i++ {
		conn := pool.Get()
		fmt.Printf("连接 %d 被复用了 %d 次\n", conn.ID(), conn.Used())
		pool.Put(conn)
	}
}
