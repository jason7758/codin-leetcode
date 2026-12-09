# atomic 常见错误

关联题目：并发安全计数器

---

## 1. 普通 ++ 不是原子操作 → 并发丢计数

**错误代码：**
```go
type Counter struct{ value int }

func (c *Counter) Inc() { c.value++ } // ❌ 不是原子操作
func (c *Counter) Value() int { return c.value }
```

`++` 编译后是三步：**读 → +1 → 写**。两个 goroutine 交叉执行时：
```
G1: 读 100
G2: 读 100
G1: 写 101
G2: 写 101  ← 丢了一个！
```

**正确做法：**
```go
import "sync/atomic"

type Counter struct{ value int64 }

func (c *Counter) Inc() { atomic.AddInt64(&c.value, 1) }   // ✅ 原子加
func (c *Counter) Value() int64 { return atomic.LoadInt64(&c.value) } // ✅ 原子读
```

---

## 2. atomic 只能操作 `int32 / int64 / uint32 / uint64 / uintptr / unsafe.Pointer`

**不能直接对 int 用 atomic（64 位系统上 int 等于 int64，但类型是 int）：**

```go
type Counter struct{ value int }

func (c *Counter) Inc() {
    atomic.AddInt64(&c.value, 1) // ❌ 编译错误：不能把 *int 传给 *int64
}
```

**必须用 int64：**
```go
type Counter struct{ value int64 } // ✅ 用 int64
```

或者把接口值改成 int，内部存 int64：
```go
type Counter struct{ value int64 }

func (c *Counter) Inc() { atomic.AddInt64(&c.value, 1) }
func (c *Counter) Value() int { return int(atomic.LoadInt64(&c.value)) }
```

---

## 3. atomic 不是万能的 → 复合操作还是需要 Mutex

atomic 只能保证**单个操作的原子性**。如果你需要"先检查再修改"的复合操作：

```go
// ❌ 错误：两个原子操作组合起来不是原子的
if atomic.LoadInt64(&c.value) > 0 {
    atomic.AddInt64(&c.value, -1)
}
// 两个 goroutine 可能同时看到 value=1，然后都执行减 1
```

**正确做法：** 用 CAS（Compare-And-Swap）循环，或者用 Mutex。
```go
// CAS 循环（自旋）
for {
    old := atomic.LoadInt64(&c.value)
    if old <= 0 {
        return // 不能再减了
    }
    if atomic.CompareAndSwapInt64(&c.value, old, old-1) {
        return // 成功
    }
    // 有人抢先改了，重试
}
```

或者直接用 Mutex：
```go
c.mu.Lock()
defer c.mu.Unlock()
if c.value > 0 {
    c.value--
}
```

---

## 4. atomic.Value 存复杂类型的坑

atomic.Value 可以存任何类型，但**存入的类型必须一致**：

```go
var v atomic.Value
v.Store("hello")  // 存 string
v.Store(123)      // ❌ panic: inconsistent store type
```

读的时候要类型断言：
```go
val := v.Load().(string) // 一定要断言
```

---

## 5. 过度使用 atomic → 代码可维护性下降

atomic 性能比 Mutex 好，但不代表 everywhere 都要用 atomic。

**对比：**

| 方式 | 场景 |
|------|------|
| atomic | 单一变量的计数、标志位 |
| Mutex | 复合操作、多字段保护、数据结构整体保护 |

如果你的 Counter 还想加个日志、打点、重置功能，用 Mutex 代码更清晰。atomic 适合"只增不改不减"的纯计数场景。

---

## 6. 没有用 `-race` 检测 → 不知道自己有数据竞争

Go 的 race detector 可以帮你发现并发 bug：

```bash
go test -race ./...
go run -race main.go
```

race detector 不是只抓"普通 map 并发读写"这种明显的错，还能抓：
- 普通变量被两个 goroutine 同时读写（即使是 int）
- 结构体字段的非原子访问
- 锁忘记加、加了两个锁顺序反了

**养成习惯：每次写完并发代码都用 `-race` 跑一遍。**
