package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// ============ 方式一：sync.Map（Go 官方线程安全 map）============

// Cache sync.Map 封装，做一个线程安全的 KV 缓存
type Cache struct {
	data sync.Map // key: string, value: string
}

// Set 写入缓存
func (c *Cache) Set(key, value string) {
	c.data.Store(key, value)
}

// Get 读取缓存，第二个返回值表示 key 是否存在
func (c *Cache) Get(key string) (string, bool) {
	v, ok := c.data.Load(key)
	if !ok {
		return "", false
	}
	return v.(string), true // 类型断言
}

// Delete 删除缓存
func (c *Cache) Delete(key string) {
	c.data.Delete(key)
}

// Range 遍历所有 key-value（类似 map 的 for range）
func (c *Cache) Range(fn func(key, value string) bool) {
	c.data.Range(func(key, value interface{}) bool {
		return fn(key.(string), value.(string))
	})
}

// ============ 方式二：map + RWMutex（对比用）============

type CacheWithRWMutex struct {
	mu   sync.RWMutex
	data map[string]string
}

func NewCacheWithRWMutex() *CacheWithRWMutex {
	return &CacheWithRWMutex{data: make(map[string]string)}
}

func (c *CacheWithRWMutex) Set(key, value string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[key] = value
}

func (c *CacheWithRWMutex) Get(key string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	v, ok := c.data[key]
	return v, ok
}

// ============ 方式三：map + Mutex（反面教材，读也要加写锁）============

type CacheWithMutex struct {
	mu   sync.Mutex
	data map[string]string
}

func NewCacheWithMutex() *CacheWithMutex {
	return &CacheWithMutex{data: make(map[string]string)}
}

func (c *CacheWithMutex) Set(key, value string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[key] = value
}

func (c *CacheWithMutex) Get(key string) (string, bool) {
	c.mu.Lock() // ❌ 读也加写锁，所有读操作串行化
	defer c.mu.Unlock()
	v, ok := c.data[key]
	return v, ok
}

// ============ 测试 ============

func main() {
	const goroutines = 100 // 100 个 goroutine 并发读写
	const opsPerGoroutine = 100
	const totalOps = goroutines * opsPerGoroutine

	// --- sync.Map 方式 ---
	fmt.Println("===== 方式一：sync.Map =====")
	cache1 := &Cache{}
	var wg1 sync.WaitGroup
	var writeCount1, readCount1 int64

	start := time.Now()
	wg1.Add(goroutines)
	for g := 0; g < goroutines; g++ {
		go func(id int) {
			defer wg1.Done()
			for i := 0; i < opsPerGoroutine; i++ {
				key := fmt.Sprintf("key-%d-%d", id, i%10)
				cache1.Set(key, "value")
				atomic.AddInt64(&writeCount1, 1)

				if v, ok := cache1.Get(key); ok && v == "value" {
					atomic.AddInt64(&readCount1, 1)
				}
			}
		}(g)
	}
	wg1.Wait()
	fmt.Printf("总耗时: %v, 写 %d, 读成功 %d\n", time.Since(start).Round(time.Millisecond), writeCount1, readCount1)

	// --- RWMutex 方式 ---
	fmt.Println("\n===== 方式二：map + RWMutex =====")
	cache2 := NewCacheWithRWMutex()
	var wg2 sync.WaitGroup
	var writeCount2, readCount2 int64

	start2 := time.Now()
	wg2.Add(goroutines)
	for g := 0; g < goroutines; g++ {
		go func(id int) {
			defer wg2.Done()
			for i := 0; i < opsPerGoroutine; i++ {
				key := fmt.Sprintf("key-%d-%d", id, i%10)
				cache2.Set(key, "value")
				atomic.AddInt64(&writeCount2, 1)

				if v, ok := cache2.Get(key); ok && v == "value" {
					atomic.AddInt64(&readCount2, 1)
				}
			}
		}(g)
	}
	wg2.Wait()
	fmt.Printf("总耗时: %v, 写 %d, 读成功 %d\n", time.Since(start2).Round(time.Millisecond), writeCount2, readCount2)

	// --- 结果汇总 ---
	fmt.Println("\n===== 结果汇总 =====")
	fmt.Printf("总操作数: %d, 写: %d, 读: %d\n", totalOps*2, writeCount1, readCount1)
	fmt.Printf("sync.Map 读成功占比: %.2f%%\n", float64(readCount1)/float64(writeCount1)*100)
}
