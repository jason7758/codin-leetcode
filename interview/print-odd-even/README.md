# Go 面试题：两协程交替打印奇偶数

## 题目描述
开两个 goroutine，一个负责打印 1~100 中的奇数，另一个负责打印偶数，严格交替输出且不乱序。

## 运行
```bash
cd interview/print-odd-even
go run main.go
```

## 核心代码讲解

### 1. 无缓冲 channel 做握手令牌

```go
ch := make(chan struct{})
```

无缓冲 channel 的读写必须**配对完成**才放行——`ch <- struct{}{}` 会阻塞直到有人 `<-ch`，反过来也一样。这刚好就是两个 goroutine 之间的"敲门接力棒"。

### 2. 先发后收 vs 先收后发

```go
// 奇数 goroutine（主动发起）
go func() {
    for i := 1; i < 100; i += 2 {
        fmt.Printf("奇数： i:%d\n", i)
        ch <- struct{}{} // 通知偶数
        <-ch             // 等偶数回
    }
    close(done)
}()

// 偶数 goroutine（被动等待）
go func() {
    for i := 2; i <= 100; i += 2 {
        <-ch                       // 先等奇数发
        fmt.Printf("偶数： i:%d\n", i)
        ch <- struct{}{}           // 回给奇数
    }
}()
```

奇数先打印 → 发令牌 → 等令牌回来；偶数先等令牌 → 打印 → 发令牌回去。谁**先打印**决定了角色，顺序永远不会乱。

### 3. 用 done channel 通知 main 退出

```go
close(done)
<-done // main 阻塞等
```

不能用 WaitGroup，因为偶数 goroutine 不主动结束 main——奇数 goroutine 在最后一轮回完令牌后 close(done)，main 收到信号退出。

## 考察知识点

| 知识点 | 作用 |
|-------|------|
| 无缓冲 channel | 实现严格的同步配对，充当 goroutine 间的信号量 |
| channel 接力 | 两个 goroutine 通过收发同一个 channel 形成严格有序 |
| 主动/被动角色 | 先发后收 vs 先收后发的角色分工决定了谁先开始 |
| done channel | 用于通知主 goroutine 所有工作完成 |

## 易错点 / 陷阱

| 坑 | 后果 |
|---|------|
| 用带缓冲 channel 当令牌 | 令牌进了缓冲区就不阻塞了，两个 goroutine 会越跑越快乱序 |
| 两个 goroutine 都"先发后收" | 会让谁也收不到对方的信号，死锁 |
| 偶数 goroutine 里 close(done) | 偶数最后一轮发完令牌后就退出了，奇数还在等收令牌会 panic（对已 close 的 channel 接收会立即返回零值，不会 panic，但打印逻辑会被打断） |

## 面试追问

### Q1: 为什么不能用 Mutex？
Mutex 只保证同时只有一个 goroutine 在执行临界区，但**不保证顺序**。两个 goroutine 可能随机抢到锁，无法做到严格的奇-偶-奇-偶。

### Q2: 如果要求打印到 100，最后一轮怎么收？
奇数打印 99 后发令牌、等令牌；偶数打印 100 后发令牌、退出。奇数收到令牌后退出。正好配对。

### Q3: 如何改成任意 N 个 goroutine？
给每个 goroutine 一个独立的 channel，形成环形接力：`chans[i]` 打印完后发令牌到 `chans[(i+1)%n]`。最后一轮需要用 done channel 广播退出信号，避免死锁。
