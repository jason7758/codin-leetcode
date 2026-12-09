# channel 常见错误

从 interview/ 下各题目中提取的 channel 使用易错点。

---

## 1. 向已关闭的 channel 发送 → panic

**错误代码：**
```go
ch := make(chan int)
close(ch)
ch <- 1 // panic: send on closed channel
```

**正确姿势：** close 必须在**所有发送者都结束之后**才能调用，而且一个 channel 只能 close 一次。用 `sync.Once` 或 `WaitGroup` 配合确保只 close 一次。

---

## 2. 重复 close 同一个 channel → panic

**错误代码：**
```go
// 多生产者场景，每个都想 close
for _, p := range producers {
    go func() {
        // ...
        close(jobs) // 多个生产者都会执行到这里
    }()
}
```

**正确姿势：** 只让**一个地方** close channel。经典做法是：等所有生产者 `wg.Wait()` 完成后，由 main 或专门的 goroutine 统一 close。

---

## 3. 无缓冲 channel 死锁（发送没人收 / 接收没人发）

**经典案例：打印奇偶交替**

**错误代码（偶数循环里只发不收）：**
```go
go func() { // 偶数
    <-ch                           // 只在循环外收一次
    for i := 2; i < 100; i += 2 {
        fmt.Println(i)
        ch <- struct{}{}           // 循环里只发不收 → 没人接就死锁
    }
}()
```

**正确原则：无缓冲 channel 要求**每一发必接**，循环里必须同时有 send 和 recv。**

```go
go func() { // 偶数
    for i := 2; i <= 100; i += 2 {
        <-ch                        // 先等奇数通知
        fmt.Println(i)
        ch <- struct{}{}            // 通知奇数
    }
}()
```

---

## 4. close channel 时机不对 → 消费者读不到完整数据

**错误代码（过早 close）：**
```go
go func() {
    for _, task := range tasks {
        jobs <- task
    }
    close(jobs) // 错误！这时候还没等消费者处理完结果
}()
```

**正确顺序（严格有序）：**
```
所有生产者 Done → close(jobs) → 消费者 range 完 jobs 后 Done → close(results) → main 退出
```

---

## 5. time.After 在循环里用 → timer 泄漏

**错误代码：**
```go
for {
    select {
    case v := <-ch:
        handle(v)
    case <-time.After(3 * time.Second): // 每次循环新建一个 timer，没人 Stop
        return
    }
}
```

**正确姿势：**
```go
timer := time.NewTimer(3 * time.Second)
defer timer.Stop()
for {
    select {
    case v := <-ch:
        handle(v)
        timer.Reset(3 * time.Second) // 收到数据后重置
    case <-timer.C:
        return
    }
}
```

---

## 6. channel 容量 = 最大并发（信号量）

**正确写法：**
```go
sem := make(chan struct{}, 5) // 最多 5 个并发

for _, task := range tasks {
    sem <- struct{}{}          // 获取令牌（满了就阻塞）
    go func() {
        defer func() { <-sem }() // 释放令牌
        process(task)
    }()
}
```

**易错点：** 忘记 `defer <-sem` 释放 → 令牌耗尽 → 后续全部阻塞死锁。

---

## 7. fan-in 忘记在所有输入结束后 close(out)

**错误代码：**
```go
func fanIn(chs ...<-chan int) <-chan int {
    out := make(chan int)
    for _, ch := range chs {
        go func(c <-chan int) {
            for v := range c {
                out <- v
            }
        }(ch)
    }
    return out // out 永远不会被 close → 调用方 range out 永远阻塞
}
```

**正确姿势：**
```go
func fanIn(chs ...<-chan int) <-chan int {
    out := make(chan int)
    var wg sync.WaitGroup
    for _, ch := range chs {
        wg.Add(1)
        go func(c <-chan int) {
            defer wg.Done()
            for v := range c { out <- v }
        }(ch)
    }
    go func() {     // 额外 goroutine 等全部结束后 close
        wg.Wait()
        close(out)
    }()
    return out
}
```

---

## 8. 连接池忘记归还 → 池耗尽

```go
func main() {
    pool := NewConnPool(10, factory)
    defer pool.Close()

    for {
        conn := pool.Get()
        // 如果这里 panic 了
        process(conn)
        pool.Put(conn) // Put 永远不会执行
    }
}
```

**正确姿势：**
```go
conn := pool.Get()
defer pool.Put(conn) // Get 完立即 defer Put，保证 panic 也能归还
process(conn)
```

---

## 9. sync.Map 不能存 nil

**错误代码：**
```go
m := sync.Map{}
m.Store("key", nil)
v, ok := m.Load("key")
// ok=false！因为 Load 内部用 val==nil 来判断"不存在"
```

**正确做法：** 需要存 nil 时用指针或特殊值包装一层。

---

## 10. 不要把 channel 当锁用

channel 是用于**通信**的，不是替代 Mutex 的。虽然理论上可以用容量 1 的 channel 做锁，但：
- 性能不如 `sync.Mutex`
- 语义不清晰（channel 的目的是传递数据，不是互斥）
- 容易忘释放导致永久阻塞

```go
// ❌ 不好
lock := make(chan struct{}, 1)
lock <- struct{}{}
defer func() { <-lock }()

// ✅ 好
var mu sync.Mutex
mu.Lock()
defer mu.Unlock()
```
