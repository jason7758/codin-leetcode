# Go 面试题：手写 sync.Once（双重检查锁）

## 题目描述
手写一个 `Once.Do(f func())`，保证传入的 f 无论被多少个 goroutine 同时调用，只执行一次。

## 运行
```bash
cd interview/once
go run main.go
```

## 核心代码讲解

### 1. 结构：原子标记 + Mutex

```go
type Once struct {
    done uint32     // 标记是否已执行过
    m    sync.Mutex // 锁保护真正执行 f 的那段
}
```

`done` 用 `uint32` 而不是 `bool`，因为要对它做**原子读写**（`atomic.LoadUint32` / `atomic.StoreUint32`）。

### 2. 双重检查锁（DCL）

```go
func (o *Once) Do(f func()) {
    // 快路径：原子读，避免每次都加锁
    if atomic.LoadUint32(&o.done) == 1 {
        return
    }
    o.m.Lock()
    defer o.m.Unlock()
    // 慢路径：拿到锁再查一遍（很多 goroutine 可能同时通过了第一次检查）
    if o.done == 0 {
        defer atomic.StoreUint32(&o.done, 1)
        f()
    }
}
```

第一次 `atomic.LoadUint32` 是**快路径**——大部分时间 done 已经是 1 了，直接返回，避免频繁加锁。
拿到锁后**再检查一遍**（第二次检查）——因为可能有多个 goroutine 同时在 "done == 0" 时通过了第一次检查，大家排队抢锁。只有第一个拿到锁的那个真正执行 f，后面的看到 done 已经是 1 了就跳过。

### 3. defer Store 在 f 之后

```go
if o.done == 0 {
    defer atomic.StoreUint32(&o.done, 1)
    f() // f 执行完，才标记 done = 1
}
```

`defer` 在函数返回前才执行。所以 f 执行期间 done 还是 0——这没问题，因为锁保证了只有一个 goroutine 在执行这段。defer 的好处是：即使 f panic，done 也会被标记（避免永久卡死）。

## 考察知识点

| 知识点 | 作用 |
|-------|------|
| 双重检查锁（DCL） | 快路径 + 慢路径，兼顾性能和正确性 |
| `sync.Mutex` | 保护真正执行 f 的临界区 |
| `sync/atomic` | 无锁读取 done 标记，快路径不走锁 |
| `defer Store` | 保证 f 执行完（或 panic 后）才标记完成 |

## 易错点 / 陷阱

| 坑 | 后果 |
|---|------|
| 没有第二次检查（只在锁外查一次） | 多个 goroutine 同时通过第一次检查，都抢到锁，都执行 f → f 执行多次 |
| done 用 bool 不用 uint32 | bool 无法直接用 atomic 操作（`LoadBool` 是 Go 1.19 才加的，老版本要转成 uint32） |
| 没有快路径（每次都加锁） | 虽然正确，但每次调用都加锁，性能差 |
| done 在 f 执行**前**就 Store | f panic 后 done 已经是 1 了，后续调用永远不会再尝试执行 f（如果 f 是可以重试的逻辑就坏了） |

## 面试追问

### Q1: 为什么原子读之后还要加 Mutex？
原子读只能保证读操作本身是原子的，但**读 done == 0 和执行 f 之间不是原子的**。中间可能有其他 goroutine 刚好把 f 执行完了。所以必须在锁里再查一次。

### Q2: Go 标准库的 sync.Once 有什么特殊处理？
Go 标准库里 `sync.Once.Do` 内部结构不同（用的是 `done uint32` + `sync.Mutex` 但实现更复杂，考虑了 f 内部再次调用 Do 的递归场景）。面试写的是简化版，足以展示双重检查锁的核心思想。

### Q3: f 内部再次调用 `once.Do(xxx)` 会怎样？
本简化版中，如果**同一个** Once 实例被递归调用，因为 Mutex 是非重入锁，f 里再调用 Do 会尝试 Lock 同一个 Mutex → **死锁**。标准库 sync.Once 处理了这种情况。
