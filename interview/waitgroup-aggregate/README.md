# Go 面试题：WaitGroup 并行任务聚合

## 题目描述
并行执行多个任务并收集所有结果。展示 4 种收集方式（含一个错误写法），以及 WaitGroup 的经典坑。

## 运行
```bash
cd interview/waitgroup-aggregate
go run main.go
```

## 核心代码讲解

### 1. 错误写法：并发 append 到同一个 slice ❌

```go
var results []int
for i, id := range ids {
    wg.Add(1)
    go func() {
        v := fetch(taskID, delays[idx])
        results = append(results, v) // ❌ 数据竞争！
    }()
}
```

`append` 不是原子的，多个 goroutine 同时 append 会导致 slice 头部被覆盖、元素丢失甚至 panic。`go run -race` 会直接报告 DATA RACE。

### 2. 方式二：预分配 + 索引写（最推荐）✅

```go
results := make([]int, len(ids)) // 预分配固定容量
wg.Add(1)
go func(idx, taskID int) {
    defer wg.Done()
    v := fetch(taskID, delays[idx])
    results[idx] = v // 固定索引写，没有竞争
}(i, id)
```

每个 goroutine 只写自己的索引位置，互不干扰。性能最好（无锁），还能**保留原始顺序**。

### 3. 方式四：channel 收集（Go 惯用法）

```go
ch := make(chan int, len(ids)) // 缓冲 = 任务数，goroutine 发完不阻塞
go func() {
    wg.Wait()
    close(ch) // 所有任务完成后 close，通知消费者退出
}()

for v := range ch {
    results = append(results, v) // 单线程 append，安全
}
```

并发写 channel 是安全的。缓冲容量等于任务数，保证所有 goroutine 发完不阻塞（否则最后一个还没发 wg.Wait 就回不来了，形成死锁）。

### 4. WaitGroup 经典坑：Add 放在 goroutine 内部

```go
// ❌ 错误：Add 在 goroutine 里，可能还没执行到 Add，main 就已经 Wait 完了
for i := 0; i < 100; i++ {
    go func() {
        wg.Add(1)          // 太迟了！
        defer wg.Done()
    }()
}
wg.Wait() // 可能立即返回，此时 goroutine 还没启动
```

`wg.Add` 必须在**启动 goroutine 之前**调用，否则存在竞态：main 的 Wait 可能在 goroutine 的 Add 之前就执行完了。

## 考察知识点

| 知识点 | 作用 |
|-------|------|
| 预分配 slice + 索引写 | 并发安全、保留顺序、无锁开销 |
| 并发写 channel 安全 | Go 原生保证 |
| 缓冲 channel 容量 = 任务数 | 保证所有 goroutine 发完不阻塞 |
| wg.Add 必须在 go 之前 | 经典竞态陷阱 |
| goroutine 捕获循环变量 | 传参 `func(idx int) {...}(i)` 而不是闭包引用 |

## 易错点 / 陷阱

| 坑 | 后果 |
|---|------|
| 并发 append 同一个 slice | 数据竞争，结果丢失或 panic |
| wg.Add 放在 goroutine 内部 | main 可能在 Add 之前就 Wait 返回 |
| 没捕获循环变量 `go func() { ... i ... }()` | 所有 goroutine 用的是同一个 i，等它们执行时循环已经跑完，i = N-1 |
| channel 缓冲小于任务数 | 最后几个 goroutine 发阻塞 → wg 等不到 Done → 死锁 |
| 忘了 close(ch) | 消费者永远等不到退出信号 |

## 面试追问

### Q1: 为什么预分配 slice 比 channel 快？
slice 索引写是纯内存写入，没有 channel 的收发开销（channel 要做锁 + 队列管理）。channel 方式多了一次数据拷贝到 channel、再从 channel 拷贝到 slice 的过程。

### Q2: channel 方式的缓冲为什么必须 = 任务数？
假设 5 个任务、缓冲 3。前 3 个 goroutine 发完就 Done 返回了，第 4 个发时缓冲满了要等消费者取走。消费者在等 `wg.Wait()` 后才开始读，但 wg.Wait 等不到——第 4 个 goroutine 还没 Done。**死锁**。

### Q3: 这三种方式怎么选？
| 需求 | 推荐 |
|------|------|
| 结果需要**保留原始顺序** | 方式二：预分配 + 索引写 |
| 不需要顺序，纯粹收集 | 方式四：channel（Go 惯用法） |
| 任务数未知或动态增长 | channel（channel 不依赖预先知道数量） |
