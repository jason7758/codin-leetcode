# Go 面试题：手写固定大小协程池

## 题目描述
实现一个固定大小的协程池，启动时就创建 N 个 worker goroutine，外部 Submit 任务放入队列，worker 从队列取任务执行。

## 运行
```bash
cd interview/goroutine-pool
go run main.go
```

## 核心代码讲解

### 1. 任务队列用无缓冲 channel

```go
type Pool struct {
    tasks chan Task
    wg    sync.WaitGroup
}

func NewPool(size int) *Pool {
    p := &Pool{tasks: make(chan Task)} // 无缓冲
    for i := 0; i < size; i++ {
        p.wg.Add(1)
        go p.worker()
    }
    return p
}
```

用**无缓冲 channel**的好处是：Submit 会**阻塞**直到有 worker 就绪并取走任务，相当于背压自动控制 Submit 速度。如果用带缓冲 channel，队列满了才会阻塞，可能积压大量任务。

### 2. worker 的循环：range + defer

```go
func (p *Pool) worker() {
    defer p.wg.Done()
    for task := range p.tasks {
        task()
    }
}
```

`for range p.tasks` 会一直读 channel，直到 channel 被 close 才退出。任务函数 panic 不会跳出循环（除非 panic 导致整个 goroutine 崩溃），但 `defer p.wg.Done()` 保证即使 panic 也会让 WaitGroup 计数减 1。

### 3. Stop：先 close 再 Wait

```go
func (p *Pool) Stop() {
    close(p.tasks)
    p.wg.Wait()
}
```

顺序很重要：**先 close channel，再等 workers 退出**。close 之后 worker 的 range 循环读完剩余任务自然退出。不能先 Wait 再 close——那样 Wait 会永远阻塞，因为 workers 在等任务永远不会自己退出。

### 4. Submit 的阻塞语义

```go
func (p *Pool) Submit(t Task) { p.tasks <- t }
```

无缓冲 channel 的发送操作会阻塞直到有 worker 在接收。这是一个典型的**背压机制**，Submit 过快会自然被限流。

## 考察知识点

| 知识点 | 作用 |
|-------|------|
| `for range ch` | worker 自动循环，channel close 后自然退出 |
| close + Wait 顺序 | 先 close 让 workers 收到退出信号，再 Wait 等收尾 |
| 无缓冲 channel | 实现背压，Submit 自然阻塞 |
| channel 方向安全 | worker 只读 tasks（隐式），Submit 只写，互不干扰 |

## 易错点 / 陷阱

| 坑 | 后果 |
|---|------|
| **先 wg.Wait() 再 close(p.tasks)** | worker 永远等任务，Wait 永远阻塞 → **死锁** |
| Stop 之后还 Submit | 向已 close 的 channel 发送 → **panic: send on closed channel** |
| `wg.Add(1)` 放在 worker 启动的 goroutine 里 | NewPool 还没启动完所有 worker，Submit 可能先执行导致 panic（还没有接收者） |
| 任务函数内部 panic | 该 worker goroutine 崩溃退出，但其他 worker 不受影响（Go 的 panic 不会跨 goroutine） |

## 面试追问

### Q1: 为什么 worker 不用带缓冲 channel？
带缓冲 channel 会让任务在队列里积压。缓冲满了 Submit 还是会阻塞，但**在缓冲不满时 worker 可以空闲很久不被唤醒**。无缓冲的好处是 Submit 和 worker 之间严格同步，worker 忙不过来 Submit 自然被限流。

### Q2: 协程池和信号量的区别？
- **信号量**：每次用 goroutine → 执行 → 退出，限制**同时运行**的数量
- **协程池**：固定 N 个 worker **常驻**，减少 goroutine 创建/销毁开销，适合短任务密集场景

### Q3: 生产级协程池需要什么？
- **缓冲任务队列**（无缓冲 Submit 太容易阻塞调用者）
- **动态扩缩容**（高峰期加 worker，低峰期回收）
- **任务超时和取消**（context 机制）
- **优雅关闭**（Stop + Wait，保证在途任务完成）
- 参考 `ants`、`go-zero/pool` 等开源实现
