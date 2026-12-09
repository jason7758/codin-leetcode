# Go 面试题：sync.Map 线程安全缓存

## 题目描述
用 `sync.Map` 实现一个线程安全的 KV 缓存，并对比 map + RWMutex 和 map + Mutex 两种手写实现，演示读多写少场景下锁粒度的差异。

## 运行
```bash
cd interview/syncmap-cache
go run main.go
```

## 核心代码讲解

### 1. sync.Map 封装（核心方式）

```go
type Cache struct {
    data sync.Map // key/value 都是 interface{}，需要类型断言
}

func (c *Cache) Get(key string) (string, bool) {
    v, ok := c.data.Load(key)
    if !ok {
        return "", false
    }
    return v.(string), true // 类型断言
}
```

`sync.Map` 内部用**只读表（read table）+ 脏表（dirty map）** 双表结构，读操作绝大部分走只读表（无锁），只有写操作才加锁。适合**读多写少、key 集合稳定**的场景。

### 2. map + RWMutex（手写版）

```go
func (c *CacheWithRWMutex) Get(key string) (string, bool) {
    c.mu.RLock()      // ✅ 读锁，多个读可以并行
    defer c.mu.RUnlock()
    v, ok := c.data[key]
    return v, ok
}

func (c *CacheWithRWMutex) Set(key, value string) {
    c.mu.Lock()       // ✅ 写锁，独占
    defer c.mu.Unlock()
    c.data[key] = value
}
```

**RLock 允许多个 reader 同时持有**，只有写操作（Lock）才互斥。在本地缓存这种读远多于写的场景，性能接近无锁。

### 3. map + Mutex（反面教材）

```go
func (c *CacheWithMutex) Get(key string) (string, bool) {
    c.mu.Lock()       // ❌ 读也加写锁，所有读串行
    defer c.mu.Unlock()
    v, ok := c.data[key]
    return v, ok
}
```

读加写锁让所有读操作**串行化**，完全浪费了 Mutex 提供的 RLock 能力。

## 考察知识点

| 知识点 | 作用 |
|-------|------|
| `sync.Map` | 官方线程安全 map，内部双表结构减少锁竞争 |
| `sync.RWMutex` | 读多写少场景，RLock 并行、Lock 独占 |
| `interface{}` + 类型断言 | sync.Map 只能存 interface{}，读取时断言 |
| `-race` 检测 | 验证并发安全的得力工具 |

## 易错点 / 陷阱

| 坑 | 后果 |
|---|------|
| sync.Map 存不同类型值 | 读取时类型断言会 panic，必须保证同 key 只存同类型 |
| sync.Map 不能用 `range` 遍历普通 map | 必须用 `data.Range(func(k, v interface{}) bool { ... })` |
| RWMutex 的 RLock 里做写操作 | 可以 Lock 升级，但 Go 的 RWMutex **不支持锁升级**（会永久阻塞） |
| 手写 map 不加锁 | 数据竞争，`go run -race` 会报错 |

## 面试追问

### Q1: sync.Map 和 map + RWMutex 谁更快？
- **写多**：RWMutex 更快（sync.Map 内部 dirty map 提升，写频繁时反而退化成全锁）
- **读多、key 稳定**：sync.Map 更快（读走只读表完全无锁）
- 实际上大多数 Go 项目里 **map + RWMutex 更通用**，sync.Map 是"为少数特殊场景设计的"（官方注释原文）

### Q2: sync.Map 适合什么时候用？
官方文档给了三条：
1. 读远多于写
2. key 集合稳定（创建后很少变化）
3. 多 goroutine 独立地访问不同的 key

### Q3: RWMutex 为什么不支持锁升级？
`RLock` → `Lock` 是升级。如果支持，在多个 reader 下第一个 reader 升级会阻塞其他 reader，但第二个 reader 可能也想升级，形成死锁。Go 官方直接不支持，要锁升级必须先 RUnlock 再 Lock。
