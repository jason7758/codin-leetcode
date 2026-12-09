# goroutine 常见错误

关联题目：协程池、errgroup、扇入扇出

---

## 1. 起了 goroutine 但没人等它结束 → 泄漏

**错误代码：**
```go
func main() {
    go func() {
        time.Sleep(10 * time.Second)
        fmt.Println("hello")
    }()
    // main 函数直接结束了 → 整个进程退出 → goroutine 被杀
}
```

进程退出时，所有 goroutine 都会被强制终止。如果你的 goroutine 还没做完事情，数据可能丢失。

**正确做法：** 用 WaitGroup / channel / context 等待。
```go
var wg sync.WaitGroup
wg.Add(1)
go func() {
    defer wg.Done()
    // ...
}()
wg.Wait()
```

---

## 2. Goroutine 池忘记 Start 过多 goroutine

**错误代码：**
```go
func NewPool(size int) *Pool {
    return &Pool{tasks: make(chan Task)} // ❌ worker 没启动
}
// Submit 会永久阻塞，因为没有 worker 从 channel 取任务
```

**正确做法：** 构造函数里就要把 worker goroutine 起好。
```go
func NewPool(size int) *Pool {
    p := &Pool{tasks: make(chan Task)}
    for i := 0; i < size; i++ {
        p.wg.Add(1)
        go p.worker() // ✅ 这里启动 worker
    }
    return p
}
```

---

## 3. 协程池 Stop 的正确顺序

**错误 Stop：**
```go
func (p *Pool) Stop() {
    close(p.tasks) // ✅ 关任务队列
    // ❌ 等所有 worker 退出
    p.wg.Wait()
}

func (p *Pool) worker() {
    defer p.wg.Done()
    for task := range p.tasks {
        // 关了之后 range 会自动退出
        task()
    }
}
```

这个**顺序其实是对的**！易错点在于 Stop 后**再 Submit** 就 panic 了（向已关闭 channel 发送）。正确用法是 Stop 之后整个 pool 就废了，不要再用。

---

## 4. goroutine 泄漏的典型模式

| 模式 | 说明 |
|------|------|
| channel 没 close，goroutine 永远阻塞在 range | 生产者提前退出但没 close channel |
| 没有配合 context，任务永远执行不完 | time.Sleep 而不是 select+ctx |
| select 没有 default 或超时，永远等不到任何 case ready | 比如两个 channel 都没人发数据 |
| 定时器没 Stop，timer goroutine 挂起 | time.NewTimer 后忘记 Stop |
| 连接池忘记 Put，Get 后没归还 | 后续 Get 永远阻塞 |

**排查 goroutine 泄漏：**
```go
// 运行时 dump goroutine
import _ "net/http/pprof"
go func() { http.ListenAndServe(":6060", nil) }()
// 访问 http://localhost:6060/debug/pprof/goroutine?debug=2
```

---

## 5. 不要起无限数量的 goroutine

**错误代码：**
```go
for _, task := range hugeTaskList { // 比如 100 万个任务
    go func(t Task) {
        process(t)
    }(task)
}
```

每个 goroutine 默认占几 KB 栈，百万级 goroutine 会把内存撑爆。

**正确做法：** 用协程池或信号量限流。
```go
// 方式 1：带缓冲 channel 做信号量
sem := make(chan struct{}, 100) // 最多 100 个并发
for _, task := range hugeTaskList {
    sem <- struct{}{}
    go func(t Task) {
        defer func() { <-sem }()
        process(t)
    }(task)
}

// 方式 2：协程池
pool := NewPool(100)
for _, task := range hugeTaskList {
    pool.Submit(func() { process(task) })
}
pool.Stop()
```

---

## 6. goroutine 内的 panic 会直接挂掉整个进程

**错误代码：**
```go
go func() {
    panic("something wrong") // ❌ 整个进程崩溃
}()
```

**正确做法：** 在 goroutine 里用 recover 捕获。
```go
go func() {
    defer func() {
        if r := recover(); r != nil {
            log.Printf("goroutine panic: %v", r)
        }
    }()
    // 业务逻辑
}()
```

> errgroup 不会自动 recover panic。如果你想让某个 goroutine 的 panic 变成 error 返回，需要自己 recover 然后返回 error。

---

## 7. 闭包捕获循环变量（经典坑）

这个也在 WaitGroup 那列过，但太常见了值得再强调一次：

```go
for _, n := range numbers {
    go func() {
        fmt.Println(n) // ❌ 所有 goroutine 打印最后一个 n
    }()
}

// ✅ 修复方式 1：循环体内重新赋值
for _, n := range numbers {
    n := n
    go func() { fmt.Println(n) }()
}

// ✅ 修复方式 2：通过参数传入
for _, n := range numbers {
    go func(x int) { fmt.Println(x) }(n)
}
```

Go 1.22 之前这个是行为 bug（Go 1.22 修复了），但面试里还会问，要记住。
