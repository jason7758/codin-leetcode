# sync.Once 常见错误

关联题目：手写 sync.Once

---

## 1. 忘记锁内第二次检查 → 重复执行

**错误代码：**
```go
type Once struct {
    done uint32
    m    sync.Mutex
}

func (o *Once) Do(f func()) {
    if atomic.LoadUint32(&o.done) == 1 {
        return
    }
    o.m.Lock()
    defer o.m.Unlock()
    // ❌ 没有在锁内二次检查！
    f()
    atomic.StoreUint32(&o.done, 1)
}
```

**时间线问题：**
```
G1: 第一次检查 done==0 → 加锁（还没拿到）
G2: 第一次检查 done==0 → 加锁（还没拿到）
G1: 拿到锁 → 执行 f → 解锁
G2: 拿到锁 → 又执行 f！❌ 重复了
```

**正确做法（双重检查锁）：**
```go
func (o *Once) Do(f func()) {
    if atomic.LoadUint32(&o.done) == 1 {
        return                    // 快路径（无锁）
    }
    o.m.Lock()
    defer o.m.Unlock()
    if o.done == 0 {            // ✅ 锁内第二次检查
        defer atomic.StoreUint32(&o.done, 1)
        f()
    }
}
```

---

## 2. 执行 f 时 panic → done 还没标记为 1 → 下一次 Do 又执行

**错误代码：**
```go
func (o *Once) Do(f func()) {
    // ...
    if o.done == 0 {
        f() // ❌ f 如果 panic，下面那行就不会执行
        atomic.StoreUint32(&o.done, 1)
    }
}
```

**正确做法：** 把标记放到 defer 里，保证无论 f 是否 panic 都能执行。
```go
if o.done == 0 {
    defer atomic.StoreUint32(&o.done, 1) // ✅ defer 保证一定执行
    f()
}
```

> Go 标准库 `sync.Once` 的实现就是这样的：`defer atomic.StoreUint32(&o.done, 1)`。

---

## 3. 调用 Do 的函数可能阻塞 → 其他 goroutine 全部等待

`sync.Once` 的语义是：**所有并发调用 Do 的 goroutine 中，只有一个真正执行 f，其余全部等待 f 执行完后再返回**。

如果 f 本身是个慢操作（比如初始化时查了一次 DB），那并发调用 Do 的所有 goroutine 都会被阻塞在 `wg.Wait()`（标准库实现内部用了 WaitGroup）。

**这是正常行为。** 理解这个语义后就不会觉得 Once 应该返回"占位值"让其他 goroutine 继续走。

---

## 4. 错误理解：Once 只执行一次，那之后再调用是不是一定安全？

Once 执行完后 done=1，后续调用直接走快路径返回，**不再加锁**。

**但注意：** f 的初始化结果本身**不是并发安全的**。Once 只保证 f 只被调用一次，不保证 f 内部初始化的数据（比如一个 map）后续可以被多个 goroutine 安全地读写。你还需要对那份数据做额外的并发保护。

---

## 5. Once 的 done 字段必须是 `uint32`，用 `bool` 不行

```go
// ❌ 错误：bool 不是原子操作
done bool

// ✅ 正确
done uint32
```

**原因：** `atomic.LoadUint32` 和 `atomic.StoreUint32` 是原子操作，底层用 CPU 指令保证。`bool` 没有对应的 atomic 函数（Go 的 atomic 包不支持 bool）。

如果你用 atomic.Bool（Go 1.19+ 有了），那 bool 也可以，但经典实现用 uint32。
