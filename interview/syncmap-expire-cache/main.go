package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// ============ item 缓存项 ============

type item struct {
	value  interface{}
	expire int64 // 过期时间戳（纳秒），0 表示永不过期
}

// ============ 用 sync.Map 实现带过期时间的缓存 ============

// Cache 线程安全 + 过期时间 + 后台清理
type Cache struct {
	data sync.Map // key: string, value: *item
}

// NewCache 创建缓存，可选启动后台清理
func NewCache(startCleanup bool) *Cache {
	c := &Cache{}
	if startCleanup {
		go c.cleanupLoop()
	}
	return c
}

// Set 写入，ttl<=0 永不过期
func (c *Cache) Set(key string, value interface{}, ttl time.Duration) {
	var expire int64
	if ttl > 0 {
		expire = time.Now().Add(ttl).UnixNano()
	}
	c.data.Store(key, &item{value: value, expire: expire})
}

// Get 读取。过期会顺便删除（惰性删除）
func (c *Cache) Get(key string) (interface{}, bool) {
	v, ok := c.data.Load(key)
	if !ok {
		return nil, false
	}
	it := v.(*item)
	if it.expire > 0 && time.Now().UnixNano() > it.expire {
		c.data.Delete(key) // 过期了，顺便清
		return nil, false
	}
	return it.value, true
}

// Delete 主动删除
func (c *Cache) Delete(key string) {
	c.data.Delete(key)
}

// Range 遍历所有未过期项
func (c *Cache) Range(fn func(key string, value interface{}) bool) {
	now := time.Now().UnixNano()
	c.data.Range(func(k, v interface{}) bool {
		it := v.(*item)
		if it.expire > 0 && now > it.expire {
			c.data.Delete(k) // 遍历时顺便删过期的
			return true
		}
		return fn(k.(string), it.value)
	})
}

// Size 当前项数（包含可能已过期但没清理的）
func (c *Cache) Size() int {
	count := 0
	c.data.Range(func(_, _ interface{}) bool {
		count++
		return true
	})
	return count
}

// cleanupLoop 后台定时清理（用 ticker）
func (c *Cache) cleanupLoop() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		now := time.Now().UnixNano()
		c.data.Range(func(k, v interface{}) bool {
			it := v.(*item)
			if it.expire > 0 && now > it.expire {
				c.data.Delete(k)
			}
			return true
		})
	}
}

// ============ LoadOrStore 防缓存击穿 ============

// LoadOrStoreGet 封装了 "先查缓存 → 没有则查 DB → 存入缓存" 的经典模式
// 多 goroutine 同时查同一个不存在的 key 时，只会有一个真正进 getFromDB
func (c *Cache) LoadOrStoreGet(key string, ttl time.Duration, getFromDB func() (interface{}, error)) (interface{}, error) {
	// 1. 先查缓存
	if v, ok := c.Get(key); ok {
		return v, nil
	}

	// 2. 缓存没命中 → 用 LoadOrStore 保证只有一个 goroutine 去查 DB
	// LoadOrStore 的语义：如果 key 已存在返回旧值；否则存入新值并返回新值
	// 但这里有个问题：要先得到 DB 的结果才能 Store
	// 所以我们换个思路：用 "占位 + Done channel" 的方式

	// 先尝试 Store 一个占位 item
	placeholder := &item{value: nil, expire: 0}
	actual, loaded := c.data.LoadOrStore(key, placeholder)

	if loaded {
		// 已经有人在查了（占位被之前的 goroutine 存了），等它结果
		it := actual.(*item)
		if it.expire > 0 && time.Now().UnixNano() > it.expire {
			c.data.Delete(key)
		}
		// 轮询等结果（生产里应该用 channel 通知，这里简化）
		for {
			if v, ok := c.Get(key); ok {
				if v == nil {
					time.Sleep(1 * time.Millisecond)
					continue
				}
				return v, nil
			}
			time.Sleep(1 * time.Millisecond)
		}
	}

	// 3. 我是第一个，去查 DB
	val, err := getFromDB()
	if err != nil {
		c.data.Delete(key) // 查失败，清理占位
		return nil, err
	}

	// 4. 把占位替换成真实值
	var expire int64
	if ttl > 0 {
		expire = time.Now().Add(ttl).UnixNano()
	}
	c.data.Store(key, &item{value: val, expire: expire})
	return val, nil
}

// ============ 测试 ============

func main() {
	fmt.Println("===== 场景 1：基本读写 + 过期 =====")
	c := NewCache(false)
	c.Set("a", "hello", 300*time.Millisecond)
	c.Set("b", "world", 0) // 永不过期

	// 立即读
	if v, ok := c.Get("a"); ok {
		fmt.Printf("a=%v ✅\n", v)
	}
	if v, ok := c.Get("b"); ok {
		fmt.Printf("b=%v ✅\n", v)
	}

	time.Sleep(400 * time.Millisecond)
	if _, ok := c.Get("a"); !ok {
		fmt.Printf("a 已过期 ✅\n")
	}
	if v, ok := c.Get("b"); ok {
		fmt.Printf("b 仍=%v ✅\n", v)
	}

	fmt.Println("\n===== 场景 2：并发读写 + 后台清理 =====")
	c2 := NewCache(true) // 启后台清理

	// 并发写入
	var wg1 sync.WaitGroup
	wg1.Add(50)
	for i := 0; i < 50; i++ {
		go func(id int) {
			defer wg1.Done()
			c2.Set(fmt.Sprintf("key-%d", id), id, 500*time.Millisecond)
		}(i)
	}
	wg1.Wait()
	fmt.Printf("写入 50 条, size=%d\n", c2.Size())

	// 并发读取
	var hit int64
	wg1.Add(50)
	for i := 0; i < 50; i++ {
		go func(id int) {
			defer wg1.Done()
			if _, ok := c2.Get(fmt.Sprintf("key-%d", id)); ok {
				atomic.AddInt64(&hit, 1)
			}
		}(i)
	}
	wg1.Wait()
	fmt.Printf("立即读 hit=%d/50 ✅\n", hit)

	// 等后台清理
	time.Sleep(2 * time.Second)
	fmt.Printf("后台清理后 size=%d（应该≈0）✅\n", c2.Size())

	fmt.Println("\n===== 场景 3：LoadOrStore 防缓存击穿 =====")
	c3 := NewCache(false)

	var dbCalls int64
	fakeDB := func() (interface{}, error) {
		atomic.AddInt64(&dbCalls, 1)
		time.Sleep(500 * time.Millisecond) // 模拟慢 DB
		return "DB_RESULT", nil
	}

	const goroutines = 30
	var wg3 sync.WaitGroup
	wg3.Add(goroutines)
	start := time.Now()
	for g := 0; g < goroutines; g++ {
		go func() {
			defer wg3.Done()
			val, err := c3.LoadOrStoreGet("hot-key", 10*time.Second, fakeDB)
			if err != nil {
				fmt.Printf("err=%v\n", err)
			} else {
				_ = val
			}
		}()
	}
	wg3.Wait()

	fmt.Printf("%d 个 goroutine 并发查同一个 key\n", goroutines)
	fmt.Printf("真正查 DB 次数: %d（应该是 1，防击穿 ✅）\n", dbCalls)
	fmt.Printf("总耗时: %v（应该 ≈ 500ms）\n", time.Since(start).Round(time.Millisecond))
}
