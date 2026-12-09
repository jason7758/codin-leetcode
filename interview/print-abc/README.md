# Go 面试题：三协程轮流打印 A/B/C

## 题目描述
开三个 goroutine，分别负责打印 A、B、C，要求严格按 A→B→C 顺序循环打印 N 轮。

## 运行
```bash
cd interview/print-abc
go run main.go
```

## 核心代码讲解

### 1. 每个 goroutine 专属一个启动 channel

```go
chans := make([]chan struct{}, n)
for i := range chans {
    chans[i] = make(chan struct{})
}
```

每个 goroutine `id` 只关心自己的 `chans[id]`——从它接收信号才开始打印，打印完向 `chans[(id+1)%n]` 发信号接力。这就形成了环形依赖。

### 2. 启动用第一个 channel 发令牌

```go
chans[0] <- struct{}{} // 手动点火，让 A goroutine 开始第一轮
```

如果不主动启动，没人会往里发第一个信号，所有 goroutine 都在阻塞等待。

### 3. 最后一轮避免死锁

```go
if j < rounds-1 {
    chans[(id+1)%n] <- struct{}{}
} else if id == n-1 {
    close(done) // 最后一个 goroutine 最后一轮打完，广播退出
}
```

最后一轮时，下一个 goroutine 不会再被通知了，否则它会永远等不到。用 `done` channel 让其他 goroutine 在最后一轮后 select 到退出信号。

### 4. select 等待 + 退出信号

```go
select {
case <-chans[id]:  // 正常被接力
case <-done:       // 或收到退出广播
    return
}
```

避免最后一轮后还阻塞在 `<-chans[id]` 上。

## 考察知识点

| 知识点 | 作用 |
|-------|------|
| 多 channel 数组 | 为每个 goroutine 分配独立的同步通道 |
| 环形接力 | `(id+1)%n` 形成循环依赖链 |
| select 多 case | 同时监听"接力信号"和"退出信号" |
| close 广播 | `close(done)` 后所有接收方同时收到零值，充当退出广播 |

## 易错点 / 陷阱

| 坑 | 后果 |
|---|------|
| 最后一轮还向 `chans[(id+1)%n]` 发信号 | 下一个 goroutine 读完后还会尝试再发令牌，没人接就**永久阻塞**（死锁） |
| 忘了 close(done) 广播 | 其他 goroutine 在最后一轮后还阻塞在 select 里，程序永远不退出 |
| 启动时没向 `chans[0]` 发信号 | 所有 goroutine 都在等，**全员死锁** |
| 用带缓冲 channel | 令牌进了缓冲区不会阻塞，多轮后打乱打印顺序 |

## 面试追问

### Q1: 为什么用多个 channel 而不是一个 Mutex？
Mutex 只保证互斥，不保证**有序唤醒**。三个 goroutine 可能随机抢到锁，无法保证 A→B→C 的顺序。

### Q2: 4 个、5 个 goroutine 怎么改？
`chans` 数组大小改成对应数量就行，循环逻辑完全一样。这就是 channel 数组的威力——扩展到 N 个是线性成本。

### Q3: 不用 done channel 能退出吗？
可以。另一种方式是最后一轮后让最后一个 goroutine close 它要发的那个 channel，下一个 goroutine 读完自然退出（`for range` 循环感知 close）。不过 `select + done` 方式更通用。
