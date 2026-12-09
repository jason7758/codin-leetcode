# Go 面试题：select + context + time.After 超时控制

## 题目描述
演示 Go 中三种超时/取消场景：正常返回、time.After 兜底超时、context 主动取消，并对比 time.After 在循环里的泄漏陷阱。

## 运行
```bash
cd interview/timeout-select
go run main.go
```

## 核心代码讲解

### 1. select 三选一：正常 / context / 兜底

```go
func doWithTimeout(ctx context.Context, ch <-chan int) (int, error) {
    select {
    case v := <-ch:
        return v, nil
    case <-ctx.Done():
        return 0, ctx.Err()
    case <-time.After(3 * time.Second):
        return 0, errors.New("timeout")
    }
}
```

三个 case 是**竞争关系**，谁先 ready 走谁：
- 数据源快 → 走 ch
- context 先被 cancel → 走 ctx.Done()
- 都没到 → 走 time.After 兜底

### 2. time.After 在循环里会泄漏 ❌

```go
// doLoopBad：每次循环都调 time.After
for i := 0; i < count; i++ {
    select {
    case v := <-ch: ...
    case <-time.After(1 * time.Second): ... // 每次新建 timer，永远不会 Stop
    }
}
```

`time.After` 内部是 `time.NewTimer`，返回的 timer 没有被 Stop。每次循环就多一个 timer 躺在内存里等时间到。循环 1000 次就泄漏 1000 个 timer。

### 3. 正确写法：NewTimer + Stop ✅

```go
// doLoopGood：手动创建 + 循环后 Stop
for i := 0; i < count; i++ {
    timer := time.NewTimer(1 * time.Second)
    select {
    case v := <-ch: ...
    case <-timer.C: ...
    }
    timer.Stop() // 释放资源
}
```

Stop 返回 false 表示 timer 已经触发过了（不影响），但 Stop 会把 timer 的 future run 从定时器队列里移除，避免泄漏。

### 4. 生产推荐：context.WithTimeout

```go
ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
defer cancel()
select {
case v := <-ch:
    fmt.Printf("结果: v=%d\n", v)
case <-ctx.Done():
    fmt.Printf("结果: err=%v\n", ctx4.Err())
}
```

context 可以在**调用链上层层传递**，父 context 超时或取消，子 context 全部感知。比 time.After 只能管自己一个函数更强大。

## 考察知识点

| 知识点 | 作用 |
|-------|------|
| `select` 多 case | 同时监听多个 channel，谁先就绪走谁 |
| `time.After` / `time.NewTimer` | 定时触发，循环里必须用 NewTimer + Stop |
| `context.WithTimeout` | 带超时的可传递取消信号 |
| `context.WithCancel` | 主动取消 |
| `defer cancel()` | 释放 context 关联的定时器资源 |

## 易错点 / 陷阱

| 坑 | 后果 |
|---|------|
| 循环里用 `time.After` | 每次循环泄漏一个 timer，循环 N 次泄漏 N 个 |
| `timer.Stop()` 没调用 | 即使 timer 已经触发过，Stop 也能避免 timer 定时器队列的残留 |
| context 用完不 `defer cancel()` | context 关联的 timer 和 goroutine 不会被回收 → 资源泄漏 |
| `select` 有多个 case 同时就绪 | Go 会随机挑一个，**不保证顺序** |

## 面试追问

### Q1: time.After 和 context 什么关系？
`time.After` 是底层，context 是上层封装。`context.WithTimeout` 内部也是用 `time.NewTimer` 实现的。生产里建议直接用 context，因为它能**跨 goroutine、跨函数层层传递**取消信号。

### Q2: 多个 context 怎么选？
用 `context.WithTimeout(parent, 1*time.Second)` 创建子 context，父取消子也取消。但 context 是**单次触发**的——一旦 Done 了就不会再重置。循环里需要每个循环创建新的 context。

### Q3: select 能监听多个 context 吗？
可以。`select { case <-ctx1.Done(); case <-ctx2.Done(); ... }`。谁先取消走谁。
