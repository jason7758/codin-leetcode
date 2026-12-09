# Go 面试题：context 带超时的并发任务（3 种模式）

## 题目描述
演示 context 超时在并发任务中的 3 种典型用法：整体超时、每个任务独立超时 + 整体超时、简化版 errgroup 模式。

## 运行
```bash
cd interview/context-timeout
go run main.go
```

## 核心代码讲解

### 1. 模式一：整体超时（一个 context 管所有）

```go
ctx, cancel := context.WithTimeout(context.Background(), timeout)
defer cancel()

for _, t := range tasks {
    go func() {
        err := workerTask(ctx, t.id, t.cost)
        // 所有任务共享同一个 ctx
    }()
}
wg.Wait()
```

所有 goroutine 监听同一个 context，任何一个任务感知到 `ctx.Done()` 就退出。适合"整个请求有 X 秒总预算"的场景。

### 2. 模式二：每个任务独立超时 + 整体超时（双层 context）

```go
mainCtx, cancelMain := context.WithTimeout(context.Background(), totalTimeout)
taskCtx, cancelTask := context.WithTimeout(mainCtx, perTaskTimeout) // 以 mainCtx 为父

// 每个任务 select 监听两个
select {
case err := <-runTask(taskCtx, id, cost): ... // 自己的
case <-mainCtx.Done(): ...                    // 或整体
}
```

context 可以**层层包裹**——子 context 会继承父 context 的取消信号。`taskCtx` 既可能被自己的 perTaskTimeout 取消，也可能被 `mainCtx` 的 totalTimeout 提前取消。

### 3. workerTask 如何感知取消

```go
func workerTask(ctx context.Context, id int, cost time.Duration) error {
    select {
    case <-ctx.Done():       // 被取消了
        return ctx.Err()
    case <-time.After(cost): // 正常执行完
        return nil
    }
}
```

这是 Go 的标准写法——把 `time.Sleep` 换成 `select { case <-time.After(cost); case <-ctx.Done() }`，让任务在取消时能**立即响应**。

### 4. defer cancelTask 必须有

```go
taskCtx, cancelTask := context.WithTimeout(mainCtx, perTaskTimeout)
go func() {
    defer cancelTask() // ✅ 任务结束后释放 timer 资源
}()
```

每个任务结束后必须 cancel 自己的 context。否则 `WithTimeout` 创建的 `time.NewTimer` 不会被回收，堆积成泄漏。

## 考察知识点

| 知识点 | 作用 |
|-------|------|
| `context.WithTimeout` | 带超时的可传递取消信号 |
| context 父子关系 | 父取消 → 所有子 context 都取消 |
| select + ctx.Done() | 任务内主动响应取消 |
| `defer cancel()` | 释放 context 关联的 timer 资源 |
| context 跨 goroutine | 取消信号能在所有 goroutine 中同时生效 |

## 易错点 / 陷阱

| 坑 | 后果 |
|---|------|
| context 用完不 defer cancel | 内部 timer 不回收，**goroutine/timer 泄漏** |
| 任务函数里 `time.Sleep` 而不是 select | context 取消后任务还在 Sleep，**无法及时响应取消** |
| 多层 context 忘记 defer 内层 cancel | 同上，内层 timer 泄漏 |
| context 是单次触发 | 一旦 Done 后就无法重置，循环里需要每次创建新 context |

## 面试追问

### Q1: context 取消后，已经在执行的任务怎么办？
**不会被强制杀掉**。Go 没有办法强制终止一个 goroutine——你只能通过 context 发信号，让 goroutine **自己退出**。如果任务内部有长循环、阻塞 IO 等，必须自己加 select 监听 ctx.Done()。

### Q2: 为什么要用 context 而不是 done channel？
- context 是**标准库定义的**，所有 Go 生态（http、grpc、db）都用它
- context 可以**层层传递**，父取消子全部取消
- context 携带**超时/截止时间**信息，done channel 只做通知
- 生产级代码应该统一用 context

### Q3: context 和 sync.Mutex 有什么关系？
没关系。context 只用来传递**取消信号**和**请求级元数据**（比如 request-id），不能用来传锁或做资源管理。context 取消后 goroutine 自己决定要不要退出。
