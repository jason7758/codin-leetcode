# Go 面试题：channel 信号量限制并发数

## 题目描述
20 个任务并发执行，但同时最多只能跑 5 个，用 channel 实现信号量。

## 运行
```bash
cd interview/semaphore
go run main.go
```

## 核心代码讲解

### 1. 带缓冲 channel 就是信号量

```go
sem := make(chan struct{}, maxConcurrent) // 容量 = 最大并发数

for _, task := range tasks {
    sem <- struct{}{}        // 先拿令牌，拿不到就阻塞
    go func(t Task) {
        defer func() { <-sem }() // 执行完归还令牌
        process(t)
    }(task)
}
wg.Wait()
```

核心逻辑：**channel 的容量就是最大并发数**。前 5 个 `sem <- struct{}{}` 都能立即完成，第 6 个开始阻塞，等前面某个 goroutine 执行完从 channel 里读走一个（`<-sem`）。

### 2. 令牌的获取和归还

```go
sem <- struct{}{}   // 获取：向 channel 写一个 struct{}{}
<-sem               // 归还：从 channel 读一个 struct{}{}（值被丢弃）
```

用 `struct{}{}` 当令牌是惯例——空结构体不占内存，channel 里只存令牌数量，不关心内容。

### 3. 注意 defer 的位置

```go
// ❌ 错：defer 在 goroutine 外面，令牌还没拿到就被 defer 了
defer func() { <-sem }()
go func() { ... }()

// ✅ 对：defer 在 goroutine 里面，令牌在 goroutine 执行时才归还
go func() {
    defer func() { <-sem }()
    process(t)
}()
```

## 考察知识点

| 知识点 | 作用 |
|-------|------|
| `make(chan struct{}, n)` | 带缓冲 channel 天然是容量为 n 的信号量 |
| 背压（backpressure） | 缓冲满时发送方阻塞，自然形成限流 |
| `struct{}{}` 空结构体 | 用作占位符，不占内存 |
| `defer` 作用域 | defer 写在哪决定什么时候执行 |

## 易错点 / 陷阱

| 坑 | 后果 |
|---|------|
| 忘记归还令牌（没 defer `<-sem`） | 令牌池耗尽，所有后续 goroutine 永远在等 → **死锁** |
| 把 `wg.Add(1)` 放在 goroutine 里面 | main 可能在 Add 之前就 Wait 了，任务还没启动就退出 |
| 用 `sync.WaitGroup` 当信号量（wg.Add 不阻塞） | WaitGroup 没有容量限制功能，加多少都不阻塞 |
| 信号量用无缓冲 channel | 那必须拿到令牌和执行 goroutine 是同一个步骤，但循环里 goroutine 是异步启的，会卡死 |

## 面试追问

### Q1: 为什么不用 `time.Sleep` 限制？
Sleep 是**盲等**，不管前面的 goroutine 是否已经结束，等错了时间要么并发不够要么超时。信号量是**按需放行**，恰好前面有空位了才放一个进来。

### Q2: 生产中有什么现成方案？
`golang.org/x/sync/semaphore` 提供了加权信号量 `semaphore.Weighted`，可以给不同 goroutine 分配不同的"重量"（有的任务占 2 个并发位，有的占 1 个）。

### Q3: 和协程池的区别？
信号量限制的是**同时在跑**的 goroutine 数，goroutine 跑完就退出了。协程池是**固定 N 个 worker goroutine 常驻**，从任务队列取任务执行。前者更轻量，后者减少 goroutine 创建销毁的开销。
