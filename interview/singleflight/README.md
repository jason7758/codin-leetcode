# Go 面试题：singleflight 防缓存击穿

## 题目描述
手写一个简化版的 `singleflight.Group`：多个 goroutine 同时请求同一个 key 时，只有一个真正执行查库逻辑，其余等待结果共享，防止缓存击穿（hot key 过期瞬间大量请求打到 DB）。

## 运行
```bash
cd interview/singleflight
go run main.go
```

## 核心代码讲解

### 1. call 结构体表示"一次正在进行的请求"

```go
type call struct {
    wg  sync.WaitGroup // 其他 goroutine 等它结束
    val interface{}    // fn 的返回值，大家共享
    err error
}

type Group struct {
    mu sync.Mutex
    m  map[string]*call // key → 正在进行的请求
}
```

每个 key 第一次进来会创建一个 call 并加入 `m`，后续同 key 请求发现 `m` 里已经有了，就等这个 call 结束，**共享它的 val 和 err**。

### 2. Do 的三段式逻辑

```go
func (g *Group) Do(key string, fn func() (interface{}, error)) (interface{}, error) {
    g.mu.Lock()
    if c, ok := g.m[key]; ok {
        g.mu.Unlock()
        c.wg.Wait()           // 等第一个 goroutine 执行完
        return c.val, c.err   // 共享结果
    }
    c := new(call)
    c.wg.Add(1)
    g.m[key] = c
    g.mu.Unlock()

    c.val, c.err = fn()        // 只有这个 goroutine 执行 fn
    c.wg.Done()                // 通知等待者

    g.mu.Lock()
    delete(g.m, key)           // 清理：下次请求又是新的
    g.mu.Unlock()
    return c.val, c.err
}
```

- **第一段**（加锁）：查 map 里有没有正在进行的 call
- **第二段**（解锁）：有就等 call.wg.Wait()；没有就新建 call 并 Add(1)，然后解锁
- **第三段**（执行）：fn 执行完 Done 通知等待者，再清理 map

### 3. 为什么必须分三段加锁？

```go
// ❌ 错误：锁内执行 fn，所有 goroutine 都要排队等 fn 完成
g.mu.Lock()
if c, ok := g.m[key]; ok { ... }
c.val, c.err = fn() // fn 可能很慢！
g.mu.Unlock()
```

锁内执行慢函数会把整个 Group 串行化，不同 key 的请求也被阻塞。所以**fn 必须在锁外执行**。

## 考察知识点

| 知识点 | 作用 |
|-------|------|
| `sync.WaitGroup` 做信号 | 后续请求等第一个请求结束 |
| 分段加锁 | 查 map、建 call、执行 fn 三段分别加锁，避免长持锁 |
| 指针共享 | 所有后续请求指向同一个 `*call`，结果天然共享 |
| map 管理 in-flight 请求 | key → 正在进行的请求，完成后 delete |

## 易错点 / 陷阱

| 坑 | 后果 |
|---|------|
| 在锁内执行 fn | 所有 key 的请求都被串行化，性能比没用 singleflight 还差 |
| 没有分段锁：Delete 在锁内但 fn 也在锁内 | fn 执行期间整个 Group 被锁住，不同 key 互相阻塞 |
| fn panic | call.wg.Done() 不会被执行 → 等待者永久阻塞（生产里要 **defer c.wg.Done()**） |
| delete(g.m, key) 放锁外 | 多个 Do 可能同时读到同一个 call，重复执行 fn |
| Group 并发调用但 map 是 nil | panic（本实现加了 `if g.m == nil { g.m = make(...) }` 保护） |

## 面试追问

### Q1: singleflight 和缓存的关系？
singleflight **不能替代缓存**。它只解决"缓存 miss 瞬间并发请求"的问题——把同一 key 的并发请求合并成一次真正查库。但查完库后你还得自己**存入缓存**，否则下次还是要重新查库。singleflight 是缓存的**伴生组件**，不是缓存本身。

### Q2: fn 执行很慢（比如 5 秒），后面进来的请求会怎样？
会一直阻塞在 `c.wg.Wait()`，等 5 秒后拿到结果。可以给 Wait 加超时（用 select + time.After 或 context），超时后放弃这次合并，自己再执行一次 fn。

### Q3: 标准库有 singleflight 吗？
在 `golang.org/x/sync/singleflight`。本实现是简化版，生产直接用 x/sync 包里的。那个包还提供了：
- **DoChan**：用 channel 通知结果，支持超时和并发取消
- **Forget**：手动 forget 某个 key 的正在进行请求
- **返回值 shared**：标记结果是共享的还是自己执行的
