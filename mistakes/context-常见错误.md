# context 常见错误

关联题目：select+context 超时、errgroup、context 并发

---

## 1. 创建 context 后忘记 defer cancel() → timer / goroutine 泄漏

**错误代码：**
```go
func DoSomething() error {
    ctx, _ := context.WithTimeout(context.Background(), 5*time.Second)
    // ❌ 没有 cancel()！WithTimeout 内部启动的 timer 不会被释放
    return doWork(ctx)
}
```

**正确姿势：** 只要创建了带 timeout / cancel 的 context，立即 `defer cancel()`。
```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel() // ✅ 释放 timer，防止泄漏
return doWork(ctx)
```

---

## 2. 任务内部不监听 ctx.Done() → 无法真正取消

**错误代码：**
```go
func task(ctx context.Context) {
    time.Sleep(10 * time.Second) // ❌ Sleep 不响应取消
    fmt.Println("done")
}
// main 里 cancel 了 ctx，但 task 还是会等 10 秒
```

**正确姿势：** 用 select 配合 time.After / 真正支持 ctx 的阻塞调用。
```go
func task(ctx context.Context) {
    select {
    case <-ctx.Done():
        fmt.Println("被取消:", ctx.Err())
    case <-time.After(10 * time.Second):
        fmt.Println("done")
    }
}
```

> time.After 也不响应取消，但它和 ctx 放在同一个 select 里，ctx 先 ready 就会优先走 ctx.Done() 分支。

---

## 3. context 不能存数据（用它做配置容器）

**错误用法：**
```go
ctx = context.WithValue(ctx, "db", dbInstance)     // ❌ key 用 string，容易冲突
ctx = context.WithValue(ctx, "config", globalCfg) // ❌ 滥用，context 不是配置传递器
```

**正确用法：** context 只用来传递**请求级别的元数据**（如 trace ID、认证信息）和**取消/超时信号**。业务依赖（db、config）应该通过函数参数显式传入。

另外，context 的 key 应该用自定义类型避免冲突：
```go
type ctxKey string
const traceIDKey ctxKey = "traceID"
ctx = context.WithValue(ctx, traceIDKey, "abc-123")
```

---

## 4. context.Background() vs context.TODO() 的选择

| 函数 | 用途 |
|------|------|
| `context.Background()` | 顶层入口（main、HTTP handler 起点），根 context |
| `context.TODO()` | 不确定用哪个 context 时占个坑（代码重构中） |

**不要在中间层用 Background()！** 应该把上游传下来的 ctx 往下传，保持整条链路的取消传递。

---

## 5. errgroup：忘记用 WithContext → 无法利用 errgroup 的取消

**错误代码：**
```go
g := &errgroup.Group{} // 用零值
g.Go(func() error {
    select {
    case <-time.After(5 * time.Second): // 不响应取消
        return nil
    }
})
```

**正确姿势：**
```go
g, ctx := errgroup.WithContext(parentCtx) // ✅ 用 WithContext
g.Go(func() error {
    select {
    case <-ctx.Done():       // ✅ 响应 errgroup 的取消
        return ctx.Err()
    case <-time.After(5 * time.Second):
        return nil
    }
})
```

---

## 6. context 超时后忘记处理 error → 把超时结果当正常结果

**错误代码：**
```go
val, err := queryDB(ctx)
fmt.Println(val) // ❌ 超时后 val 可能是零值或脏数据
```

**正确姿势：** 先检查 err。
```go
val, err := queryDB(ctx)
if err != nil {
    if errors.Is(err, context.DeadlineExceeded) {
        return errors.New("请求超时")
    }
    return err
}
fmt.Println(val)
```

---

## 7. context 派生的 context 继承父 context 的取消信号

```go
parent, cancelParent := context.WithCancel(context.Background())
child, _ := context.WithCancel(parent) // child 是 parent 派生的

cancelParent() // parent 被取消 → child 也会被取消！
```

**不要以为子 context 取消独立：** 父 context cancel 会级联取消所有子 context。如果你需要独立取消，就不要让它们有父子关系。

---

## 8. 把 ctx 传给 time.After 没用

```go
select {
case <-ctx.Done():          // ✅ 响应取消
case <-time.After(5 * time.Second): // ❌ 不会因为 ctx 取消而提前返回
}
```

`time.After` 和 `time.NewTimer` 都不接受 context 参数，它们只能用 `Stop()` 手动停止。正确姿势是**两个 case 都放在同一个 select 里**，ctx.Done() ready 了就直接走那个分支，timer 自然被丢弃（后续会被 GC 回收，不用担心泄漏）。
