package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// ============ 带过期时间的并发缓存 ============

// item 缓存项，记录值和过期时间
type item struct {
	value  interface{}
	expire int64 // 过期时间戳（纳秒）
}

// Cache 带过期时间的线程安全缓存
type Cache struct {
	mu    sync.RWMutex
	items map[string]*item
}

// NewCache 创建缓存，可选启动后台清理 goroutine
func NewCache(startCleanup bool) *Cache {
	c := &Cache{items: make(map[string]*item)}
	if startCleanup {
		go c.cleanupLoop() // 每 1 秒清理一次过期项
	}
	return c
}

// Set 写入缓存，ttl 是过期时间。ttl <= 0 表示不过期
func (c *Cache) Set(k string, v interface{}, ttl time.Duration) {
	var expire int64
	if ttl > 0 {
		expire = time.Now().Add(ttl).UnixNano()
	} else {
		expire = 1<<62 - 1 // 用一个超大值表示永不过期
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[k] = &item{value: v, expire: expire}
}

// Get 读取缓存，自动判断是否过期
// 返回值：value, 是否存在且未过期
func (c *Cache) Get(k string) (interface{}, bool) {
	c.mu.RLock()
	it, ok := c.items[k]
	c.mu.RUnlock()

	if !ok {
		return nil, false
	}
	// 过期了
	if time.Now().UnixNano() > it.expire {
		c.Delete(k) // 顺便清理一下
		return nil, false
	}
	return it.value, true
}

// Delete 主动删除
func (c *Cache) Delete(k string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.items, k)
}

// Size 返回当前缓存项数（包含可能已过期但没清理的）
func (c *Cache) Size() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.items)
}

// cleanupLoop 后台定时清理过期项
func (c *Cache) cleanupLoop() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		c.mu.Lock()
		now := time.Now().UnixNano()
		for k, it := range c.items {
			if now > it.expire {
				delete(c.items, k)
			}
		}
		c.mu.Unlock()
	}
}

// ============ 测试 ============

func main() {
	fmt.Println("===== 场景 1：基本读写 + TTL 过期 =====")
	c := NewCache(false) // 不启后台清理，只用惰性删除

	c.Set("a", "hello", 500*time.Millisecond)
	c.Set("b", "world", 2*time.Second)
	c.Set("c", "forever", 0) // 0 表示永不过期

	// 立即读取
	if v, ok := c.Get("a"); ok {
		fmt.Printf("a=%v, ok=%v（应该存在）\n", v, ok)
	}

	// 过 600ms，a 应该过期了
	time.Sleep(600 * time.Millisecond)
	if v, ok := c.Get("a"); !ok {
		fmt.Printf("a=%v, ok=%v（应该过期，惰性删除）✅\n", v, ok)
	}
	if v, ok := c.Get("b"); ok {
		fmt.Printf("b=%v, ok=%v（应该还没过期）✅\n", v, ok)
	}
	if v, ok := c.Get("c"); ok {
		fmt.Printf("c=%v, ok=%v（永不过期）✅\n", v, ok)
	}

	fmt.Println()
	fmt.Println("===== 场景 2：并发读写 + 过期 =====")
	c2 := NewCache(false)
	var wg sync.WaitGroup
	var hit, miss int64

	// 并发写入：100 个 key，TTL 200ms
	wg.Add(100)
	for i := 0; i < 100; i++ {
		go func(id int) {
			defer wg.Done()
			key := fmt.Sprintf("key-%d", id)
			c2.Set(key, id, 200*time.Millisecond)
		}(i)
	}
	wg.Wait()
	fmt.Printf("写入完成, 当前 size=%d\n", c2.Size())

	// 立即并发读取，应该全部命中
	wg.Add(100)
	for i := 0; i < 100; i++ {
		go func(id int) {
			defer wg.Done()
			key := fmt.Sprintf("key-%d", id)
			if _, ok := c2.Get(key); ok {
				atomic.AddInt64(&hit, 1)
			} else {
				atomic.AddInt64(&miss, 1)
			}
		}(i)
	}
	wg.Wait()
	fmt.Printf("立即读: hit=%d, miss=%d\n", hit, miss)

	// 等 300ms 后再读，应该全部过期
	time.Sleep(300 * time.Millisecond)
	hit, miss = 0, 0
	wg.Add(100)
	for i := 0; i < 100; i++ {
		go func(id int) {
			defer wg.Done()
			key := fmt.Sprintf("key-%d", id)
			if _, ok := c2.Get(key); ok {
				atomic.AddInt64(&hit, 1)
			} else {
				atomic.AddInt64(&miss, 1)
			}
		}(i)
	}
	wg.Wait()
	fmt.Printf("过期后读: hit=%d, miss=%d（应该全部 miss）✅\n", hit, miss)

	fmt.Println()
	fmt.Println("===== 场景 3：后台定时清理 =====")
	c3 := NewCache(true) // 启后台清理
	for i := 0; i < 50; i++ {
		key := fmt.Sprintf("temp-%d", i)
		c3.Set(key, i, 500*time.Millisecond) // 500ms 过期
	}
	fmt.Printf("写入后 size=%d\n", c3.Size())

	time.Sleep(2 * time.Second) // 等后台清理跑完 2 轮
	fmt.Printf("后台清理后 size=%d（应该接近 0）✅\n", c3.Size())
}
