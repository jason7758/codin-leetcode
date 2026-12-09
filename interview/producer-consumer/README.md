# Go 面试题：生产者消费者模式

## 题目要求

模拟多生产者-多消费者模型：
- 2 个生产者，每个产生 5 个任务
- 3 个消费者，并发处理任务
- 任务队列缓冲区大小为 5
- 所有任务处理完后程序正常退出，不能死锁

## 运行

```bash
cd interview/producer-consumer
go run main.go
```

## 核心代码

> 文件：[main.go](main.go)

## 实现要点

### 1. 带缓冲 channel 做队列

```go
jobs := make(chan Job, 5)
```

- **缓冲区有空间**时，生产者写进去不会阻塞（异步）
- **缓冲区满了**，生产者阻塞——这就是**背压**（backpressure），防止生产过快撑爆内存
- **缓冲区空了**，消费者阻塞——等新任务来

### 2. 两个 WaitGroup 分开用

```go
var prodWG sync.WaitGroup // 管生产者
var consWG sync.WaitGroup // 管消费者
```

这是**避免死锁的关键**！不能混用一个 WaitGroup，否则：
- 消费者在等 `jobs` 被 close 才会退出循环
- WaitGroup 在等所有 goroutine Done
- 没人去 close(jobs) → 所有 goroutine 都在等 → **死锁**

### 3. close 通知是退出信号

```go
go func() {
    prodWG.Wait()
    close(jobs)  // 生产者全完了，通知消费者：没新任务了
}()

go func() {
    consWG.Wait()
    close(results) // 消费者全完了，通知 main：没新结果了
}()
```

channel 被 close 后：
- **接收方**：`for range jobs` 读完剩余数据后自动退出
- **发送方**：向已 close 的 channel 发送会 panic

所以 close 谁、什么时候 close 是严格有序的：
```
生产者全部 Done → close(jobs) → 消费者读完 Done → close(results) → main 退出
```

### 4. 函数签名体现 channel 方向

```go
func producer(id int, jobs chan<- Job, ...)   // 只能写 jobs
func consumer(id int, jobs <-chan Job, ...)   // 只能读 jobs
```

- `chan<-` 表示**只读**，编译器会阻止你写它
- `<-chan` 表示**只写**，编译器会阻止你读它
- 防止函数里误操作 channel，是 Go 的类型安全手段

## 执行流程图

```mermaid
flowchart TD
    Start(["main 启动"]) --> CreateChan["创建 jobs 和 results channel"]
    CreateChan --> CreateWG["创建 prodWG 和 consWG"]

    CreateWG --> LaunchProd["启动 2 个生产者 goroutine"]
    LaunchProd --> LaunchCons["启动 3 个消费者 goroutine"]
    LaunchCons --> LaunchCloseJobs["启动 goroutine 等 prodWG 结束"]
    LaunchCloseJobs --> LaunchCloseResults["启动 goroutine 等 consWG 结束"]
    LaunchCloseResults --> MainRange{"main range results"}

    LaunchProd --> ProdLoop["生产者循环产生任务"]
    ProdLoop --> WriteJobs["jobs 有空间<br/>写入任务; 满了就阻塞"]
    WriteJobs --> ProdDone{"所有生产者<br/>完成?"}

    ProdDone -- "是" --> CloseJobs["close(jobs)"]
    ProdDone -- "否" --> ProdLoop

    LaunchCons --> ConsLoop{"range jobs"}
    CloseJobs --> ConsLoop
    ConsLoop -- "有任务" --> DoWork["消费者处理任务"]
    DoWork --> WriteResults["写入 results"]
    WriteResults --> ConsLoop
    ConsLoop -- "jobs close 且读完" --> ConsDone{"所有消费者<br/>完成?"}

    ConsDone -- "是" --> CloseResults["close(results)"]
    ConsDone -- "否" --> ConsLoop

    CloseResults --> MainRange
    MainRange -- "有结果" --> PrintResult["打印结果"]
    PrintResult --> MainRange
    MainRange -- "results close 且读完" --> Finish(["程序结束"])
```

## 面试高频追问

### Q1: 为什么要用带缓冲 channel？无缓冲行不行？

可以。无缓冲 channel 的特点是**必须读写同时就绪**，生产者写完就得等消费者来取，消费者取完就得等生产者继续产。相当于同步模式，没有缓存层。带缓冲则允许生产者短暂领先，平滑突发流量。

### Q2: 为什么必须两个 WaitGroup？

如果只一个 WaitGroup，消费者在等 `close(jobs)` 才会 `wg.Done()`，而 close(jobs) 需要等 `wg.Wait()` 返回，形成循环等待——**经典死锁**。

### Q3: 什么时候 close channel？

**原则：谁创建谁 close**，或者**谁是最后一个发送者谁 close**。close 后不能再 send，否则 panic。

### Q4: 消费者如何退出？

两种方式：
1. **`for range jobs`** — jobs 被 close 后自然退出（本示例用的方式）
2. **done channel 或 context** — 主动通知退出，适合需要立即中止的场景

### Q5: 多生产者场景下谁来 close(jobs)？

等所有生产者完成后再 close。用 `WaitGroup` 或 `sync.Once`（防止重复 close panic）。

## 关键知识点总结

| 知识点 | 作用 |
|-------|------|
| `make(chan T, n)` | 创建带缓冲 channel，n 是缓冲区大小 |
| `chan<- / <-chan` | channel 方向限制，编译期防止误用 |
| `for range ch` | 自动循环，close 后读完退出 |
| `defer wg.Done()` | 保证 goroutine 退出时一定通知，防止 panic 漏调 |
| `close(ch)` | 关闭 channel，通知接收方"不会再有数据" |
| **不要重复 close 同一个 channel** | 否则 panic |
