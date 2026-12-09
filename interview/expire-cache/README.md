# Go 面试题：map + RWMutex 带过期缓存（含后台清理）

## 题目描述
实现一个带 TTL 过期时间的线程安全缓存，用 map + RWMutex 保护并发访问，Get 时惰性删除过期项，可选启动后台定时清理 goroutine。

## 运行
```bash
cd interview/expire-cache
go run main.go
```

## 核心代码讲解

### 1. item 结构体 + 过期时间戳

```go
type item struct {
    value  interface{}
    expire int64 // 纳秒时间戳。用 1<<62-1 表示永不过期
}
```

为什么用 `int64` 时间戳而不是 `time.Time`？因为 `int64` 可以和 `time.Now().UnixNano()` 直接做大小比较，简单高效。永不过期用 `1<<62-1` 而不是 0，避免 0 和 nil 的歧义。

### 2. Get 的惰性删除

```go
func (c *Cache) Get(k string) (interface{}, bool) {
    c.mu.RLock()
    it, ok := c.items[k]
    c.mu.RUnlock() // 先释放读锁，避免后续 Delete 加写锁时锁升级死锁

    if !ok {
        return nil, false
    }
    if time.Now().UnixNano() > it.expire {
        c.Delete(k) // 过期了，顺便清掉
        return nil, false
    }
    return it.value, true
}
```

**先 RUnlock 再 Delete**——因为 RWMutex 不支持锁升级。如果拿着读锁去 Lock（Delete 里要 Lock），会永久阻塞。

### 3. 后台定时清理

```go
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
```

`for range ticker.C` 自动循环收到下一个 tick。**遍历 map 时 delete 是安全的**——Go 允许在 `for range map` 中删除当前元素。

### 4. Set 里处理永不过期

```go
if ttl > 0 {
    expire = time.Now().Add(ttl).UnixNano()
} else {
    expire = 1<<62 - 1 // 永不过期
}
```

`1<<62 - 1` 是个超大的时间戳（大约 146 年之后），比任何合理的 TTL 都大，方便 Get 里统一判断。

## 考察知识点

| 知识点 | 作用 |
|-------|------|
| `sync.RWMutex` | 保护 map 的并发读写 |
| 惰性删除 vs 定时清理 | Get 时才删 vs 后台周期性扫 |
| RWMutex 锁升级死锁 | 不能 RLock 后直接 Lock |
| `time.Ticker` 定时触发 | 后台清理周期执行 |
| 遍历 map 时安全 delete | Go 语言保证 |

## 易错点 / 陷阱

| 坑 | 后果 |
|---|------|
| RLock 里直接 Lock（想升级锁） | **永久阻塞**，RWMutex 不支持升级 |
| 后台清理 goroutine 没有 Stop 机制 | 程序退出时 goroutine 泄漏（可以用 context 或 done channel 控制） |
| expire 存 `time.Time` 而不是 int64 | `time.Time` 的零值比较、序列化都不方便 |
| 遍历 map 时用 value 迭代器删除当前项 | Go 允许，但**不要在 range 里修改 map 的其他 key**（添加/删除）会导致未定义行为 |
| 永不过期用 `0` 或 `nil` | Get 时判断条件复杂（既要判断 0 又要判断过期），容易出错 |

## 面试追问

### Q1: 惰性删除 vs 后台清理哪个更好？
- **惰性删除**：内存过期项可能堆积不被清理，但实现简单，没有额外 goroutine
- **后台清理**：定期释放内存，但需要额外 goroutine，且要考虑何时启动/停止
- **实际生产**：一般**两者都用**——Get 时做惰性删除，同时后台周期性清理无人访问的过期项

### Q2: 用 `sync.Map` 代替 map + RWMutex 可以吗？
可以，`sync.Map` 内部已经做了并发保护。但 sync.Map 用 `interface{}` 存值，需要额外的类型断言开销，而且遍历只能用 `Range` 方法（不如直接 `for range map` 自然）。对于缓存场景，两者性能接近。

### Q3: 后台清理 goroutine 怎么优雅退出？
用 context 控制。`NewCache` 接收一个 `ctx context.Context`，cleanupLoop 里用 `select { case <-ticker.C: ...; case <-ctx.Done(): return }`。这是 Go 里 goroutine 生命周期管理的标准方式。
