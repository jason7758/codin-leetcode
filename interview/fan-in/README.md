# Go 面试题：fan-in 合并多个 channel

## 题目描述
多个生产者各自往自己的 channel 里生产数据（速度不同），用 fan-in 模式把所有 channel 的数据合并到一个输出 channel，供消费者统一读取。

## 运行
```bash
cd interview/fan-in
go run main.go
```

## 核心代码讲解

### 1. fan-in 的实现结构

```go
func fanIn(chs ...<-chan int) <-chan int {
    out := make(chan int)
    var wg sync.WaitGroup

    for _, ch := range chs {
        wg.Add(1)
        go func(c <-chan int) {
            defer wg.Done()
            for v := range c {
                out <- v        // 转发到输出 channel
            }
        }(ch)
    }

    go func() {
        wg.Wait()
        close(out) // 所有输入都关了，才能关 out
    }()
    return out
}
```

为每个输入 channel 起一个**专属转发 goroutine**，把各自的 `in → out`。再单独起一个 goroutine 等所有转发完了再 close out。

### 2. 关键：谁来 close out？

```go
go func() {
    wg.Wait()        // 所有输入都读完并 close 了
    close(out)       // 此时才能安全关闭 out
}()
```

必须等**所有**输入 channel 都 close 之后才能 close out。否则可能还有 goroutine 在往 out 里发数据——向已 close 的 channel 发送会 panic。

### 3. 无缓冲 vs 带缓冲的影响

```go
out := make(chan int)           // 无缓冲：转发和消费者严格同步
out := make(chan int, len(chs)) // 带缓冲：允许一定积压
```

无缓冲 out 意味着生产者（转发 goroutine）和消费者**严格配对**，如果消费者慢，所有转发 goroutine 都被阻塞在 `out <- v`，进而阻塞上游生产者。带缓冲可以缓解，但不能解决根本问题（消费者太慢时缓冲也会满）。

## 考察知识点

| 知识点 | 作用 |
|-------|------|
| 每个输入一个转发 goroutine | 并行接收，不阻塞其他输入 |
| WaitGroup 等全部读完再 close | 保证 out 关闭时没有 goroutine 在发送 |
| channel 方向 `< -chan int` | 输入 channel 明确标记为只读，类型安全 |
| close 传播链 | 输入 close → 转发 goroutine 退出 → wg.Done → wg.Wait → close(out) |

## 易错点 / 陷阱

| 坑 | 后果 |
|---|------|
| 某个转发 goroutine 还在 `out <- v` 时 close(out) | **panic: send on closed channel** |
| 转发 goroutine 里 `out <- v` 被消费者卡住 | 该转发 goroutine 阻塞，对应的上游生产者也会被阻塞（如果上游也是无缓冲） |
| 没有那个等 wg 的协调 goroutine | 无法知道什么时候可以安全 close(out)，消费者会永远阻塞在 range 上 |

## 面试追问

### Q1: 为什么不能用 select 多个 case 代替？
`select { case v := <-ch1; case v := <-ch2; ... }` 只能处理**有限个** channel，而且每次 select 会随机挑一个就绪的。如果输入 channel 数量不确定（作为参数传入），select 写法就不行了。fan-in 的"一输入一转发"方案是**动态适配**的。

### Q2: fan-in 和 fan-out 的关系？
- **fan-out**：一个 channel 分发到多个 worker goroutine（生产者 → N 个消费者）
- **fan-in**：多个 channel 合并到一个（N 个生产者 → 一个消费者）
两者常搭配出现，比如主 channel → fan-out 给 N 个 worker 处理 → fan-in 收结果。

### Q3: 生产级有现成库吗？
`golang.org/x/sync/errgroup` 可以做 fan-out；fan-in 没有现成库，但实现就是上面这段代码，已经是业界标准写法。
