# 第 10 章 · select 与 context

> 对应复习册章节：**第二篇 · 并发编程 · 10 select 与 context**

## 推荐代码

| 题目 | 目录 | 核心模式 |
|------|------|---------|
| select + context + time.After 超时 | [`timeout-select`](../../timeout-select/) | 三选一：channel / ctx.Done / time.After |
| context 实现带超时的并发任务 | [`context-timeout`](../../context-timeout/) | 整体超时 / 每任务独立超时 / errgroup 风格 |
| 手写 errgroup（含限流） | [`errgroup-timeout`](../../errgroup-timeout/) | 任一失败 → 全组取消，sync.Once 收集首个错误 |

## context 使用守则

| 守则 | 说明 |
|------|------|
| 必须 `defer cancel()` | `WithTimeout` / `WithCancel` 返回的 cancel 不调会泄漏 |
| 子 context 继承父取消 | 父 cancel 了子全部自动 cancel（链式传播） |
| 任务必须主动监听 `ctx.Done()` | 不 select 就不响应取消（比如阻塞的 `http.Get` 要传 ctx） |
| 不要把 context 存到 struct 里 | 每次请求临时创建，用参数传递 |

## select 核心

| 知识点 | 结论 |
|--------|------|
| 多个 case 同时 ready | **随机选一个**，不要依赖顺序 |
| `case <-time.After` 不响应 ctx | 就算 ctx 取消了，time.After 到点还是会触发 |
| select + default | 非阻塞收发，没准备好就走 default |

## time.After 陷阱

```go
// ❌ 循环里用 → 每次新建 timer 不回收 → 泄漏
for {
    select {
    case <-time.After(3 * time.Second):
        // ...
    }
}

// ✅ 正确：循环外用 time.NewTimer，循环内 reset
timer := time.NewTimer(3 * time.Second)
defer timer.Stop()
for {
    timer.Reset(3 * time.Second)
    select {
    case <-timer.C:
        // ...
    }
}
```
