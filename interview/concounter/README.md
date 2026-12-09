# Go 面试题：并发安全计数器

## 题目描述
1000 个 goroutine 同时对同一个计数器做累加，比较互斥锁、原子操作、单 goroutine + channel 三种实现方式，并展示错误写法的后果。

## 运行
```bash
cd interview/concounter
go run main.go
```

## 核心代码讲解

### 1. Mutex 方式：最简单直观

```go
type MutexCounter struct {
    mu    sync.Mutex
    value int
}

func (c *MutexCounter) Inc() {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.value++
}
```

`int` 的自增 `value++` 在 CPU 层是**读-改-写**三步，并发下必须加锁串行化。适合读写都不频繁、需要保护的数据结构不止一个字段的场景。

### 2. Atomic 方式：最高效

```go
type AtomicCounter struct {
    value int64
}

func (c *AtomicCounter) Inc() { atomic.AddInt64(&c.value, 1) }
```

CAS 指令在硬件层面保证原子性，不涉及内核态切换，比 Mutex 快一个数量级。但只能做单个值的操作，复杂结构还是得用锁。**注意字段必须是 64 位对齐的（int64），否则 32 位平台上 atomic 会 panic**。

### 3. 单 goroutine + channel（Actor 模式）

```go
type ChannelCounter struct {
    incCh   chan struct{}
    valueCh chan int
}

go func() {
    var value int
    for {
        select {
        case <-c.incCh:       value++
        case c.valueCh <- value:
        }
    }
}()
```

整个计数逻辑被限制在**一个 goroutine** 里，天然没有数据竞争。外部通过 channel 发命令。代价是 `Inc()` 会阻塞（channel 没有缓冲时），但完全不需要锁。

### 4. 反面教材：直接 ++

```go
wrongValue++ // ❌ 多个 goroutine 并发读写
```

结果永远小于期望值。Go 有 `-race` 检测工具：`go run -race main.go` 会直接报 `WARNING: DATA RACE`。

## 考察知识点

| 知识点 | 作用 |
|-------|------|
| `sync.Mutex` | 通用互斥锁，保护任意临界区 |
| `sync/atomic` | 硬件级原子操作，单值自增最高效 |
| `select + channel` | Actor 模式，把数据所有权限制在一个 goroutine |
| `-race` 检测 | Go 自带的数据竞争检测器 |
| `int64` 对齐 | atomic 操作的字段必须 64 位对齐 |

## 易错点 / 陷阱

| 坑 | 后果 |
|---|------|
| 忘记 `defer c.mu.Unlock()` | goroutine panic 后锁永远不释放，后续所有 goroutine 永久阻塞（死锁） |
| atomic 作用于 `int` 类型（32 位平台） | panic：`runtime error: sync/atomic: add on misaligned 8-byte value` |
| Mutex 不是 RWMutex 但把所有读都加锁 | 读多写少场景性能差 |
| ChannelCounter 没有 Close 方法 | 内部 goroutine 永远不会退出，**goroutine 泄漏** |

## 面试追问

### Q1: 三种方式选哪个？
- 只做单值自增 → **atomic**（性能最好）
- 需要保护多个字段 → **Mutex**
- 想无锁、或者逻辑特别复杂 → **channel + select**（Actor 模式）

### Q2: Mutex 和 atomic 底层区别？
Mutex 用 CAS + 睡眠队列实现，竞争时会让 CPU 睡眠让出；atomic 纯 CPU CAS 指令，竞争时会在 CPU 上自旋。

### Q3: 为什么 `sync.Map` 里的 Load/Store 不用 atomic？
因为 map 是复合结构，单个 atomic 保护不了。sync.Map 内部做了分桶和只读/脏表的分离来减少锁竞争，适用**读多写少、key 比较稳定**的场景。
