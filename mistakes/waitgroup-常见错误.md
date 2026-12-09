# WaitGroup 常见错误

关联题目：WaitGroup 聚合、生产者消费者

---

## 1. Add 放在 goroutine 内部 → 竞态

**错误代码：**
```go
for _, task := range tasks {
    go func(t Task) {
        wg.Add(1)       // ❌ main 可能还没看到 Add，Wait 就返回了
        defer wg.Done()
        process(t)
    }(task)
}
wg.Wait()
```

**正确姿势：** Add 必须在启动 goroutine **之前**调用。
```go
for _, task := range tasks {
    wg.Add(1)           // ✅ 在 go func 之前
    go func(t Task) {
        defer wg.Done()
        process(t)
    }(task)
}
wg.Wait()
```

---

## 2. 混用一个 WaitGroup 导致死锁（生产者消费者）

**错误思路：**
```
消费者 → 等 close(jobs) 才会 wg.Done()
close(jobs) → 等 wg.Wait() 返回才会执行
wg.Wait() → 等消费者 Done 才会返回
→ 循环等待，死锁！
```

**正确做法：** 用**两个 WaitGroup** 各司其职。
```go
var prodWG sync.WaitGroup // 只管生产者
var consWG sync.WaitGroup // 只管消费者

// 生产者
for i := 0; i < N; i++ {
    prodWG.Add(1)
    go func() { defer prodWG.Done(); producer() }()
}

// 等所有生产者结束 → close(jobs)
go func() {
    prodWG.Wait()
    close(jobs)
}()

// 消费者
for i := 0; i < M; i++ {
    consWG.Add(1)
    go func() { defer consWG.Done(); consumer() }()
}

consWG.Wait() // 等所有消费者结束
```

---

## 3. 并发写 slice 忘记加锁 → 数据丢失

**错误代码：**
```go
var results []int
var wg sync.WaitGroup

for i := 0; i < 100; i++ {
    wg.Add(1)
    go func(n int) {
        defer wg.Done()
        results = append(results, n*2) // ❌ 多个 goroutine 同时 append
    }(i)
}
wg.Wait()
```

**正确做法（三种）：**

```go
// 方式 1：预分配 + 按索引写（有序，推荐）
results := make([]int, 100)
wg.Add(100)
for i := 0; i < 100; i++ {
    go func(n int) {
        defer wg.Done()
        results[n] = n * 2
    }(i)
}
wg.Wait()

// 方式 2：Mutex + append（无序）
var mu sync.Mutex
var results []int
// ...
defer func() {
    mu.Lock()
    results = append(results, n*2)
    mu.Unlock()
}()

// 方式 3：channel 收集（无序）
resultCh := make(chan int, 100)
defer func() { resultCh <- n * 2 }()
// 然后 main range resultCh
```

---

## 4. 循环变量捕获问题

**错误代码：**
```go
for _, task := range tasks {
    wg.Add(1)
    go func() {
        defer wg.Done()
        process(task) // ❌ task 是循环变量，所有 goroutine 共享同一个
    }()
}
```

所有 goroutine 拿到的 `task` 都是**循环结束后最后一个值**。

**正确姿势：**
```go
for _, task := range tasks {
    task := task            // ✅ 用 := 捕获当前值
    wg.Add(1)
    go func() {
        defer wg.Done()
        process(task)
    }()
}
// 或者通过参数传入
go func(t Task) {
    defer wg.Done()
    process(t)
}(task)
```

---

## 5. WaitGroup 的 Done 次数不够 → Wait 永远阻塞

**错误代码：**
```go
wg.Add(3)
go func() { defer wg.Done(); work1() }()
go func() { defer wg.Done(); work2() }()
// work3 忘记启动了 → wg.Wait() 永远阻塞
```

**正确做法：** 尽量用 `defer wg.Done()` + `wg.Add(1)` 紧邻 `go func()`，避免中间跳过。

---

## 6. WaitGroup 的 Done 次数过多 → panic

```go
wg.Add(1)
wg.Done()
wg.Done() // panic: sync: negative WaitGroup counter
```

**要点：** Add 的次数必须和 Done 严格匹配。尤其是在错误处理分支里不要多加 Done。
