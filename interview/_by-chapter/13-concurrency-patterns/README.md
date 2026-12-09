# 第 13 章 · 常见并发模式速查

> 对应复习册章节：**第二篇 · 并发编程 · 13 常见并发模式速查**
>
> 本章把前面分散在 channel / select / sync 三章的代码串成完整速查表

## 模式速查表

| 模式 | 核心结构 | 推荐代码 |
|------|---------|---------|
| 生产者-消费者 | chan + 两个 WaitGroup | [`producer-consumer`](../../producer-consumer/) |
| 双协程接力（奇偶数） | 无缓冲 chan 做令牌 | [`print-odd-even`](../../print-odd-even/) |
| N 协程环形接力（ABC） | N 个 chan，环形通知 | [`print-abc`](../../print-abc/) |
| 信号量（限流） | `make(chan struct{}, N)` | [`semaphore`](../../semaphore/) |
| 固定大小协程池 | `chan Task` + worker 池 | [`goroutine-pool`](../../goroutine-pool/) |
| fan-in（合并 channel） | 每输入一个转发 goroutine + 全部结束后 close(out) | [`fan-in`](../../fan-in/) |
| 连接池 | 带缓冲 chan = 连接数 | [`conn-pool`](../../conn-pool/) |
| 超时控制 | select + ctx.Done + time.After | [`timeout-select`](../../timeout-select/) |
| context 超时 | WithTimeout / 链式传递 / 主动监听 Done | [`context-timeout`](../../context-timeout/) |
| errgroup | WaitGroup + 首个错误收集 + 全组取消 | [`errgroup-timeout`](../../errgroup-timeout/) |
| 并行聚合 | WaitGroup + 预分配 slice + 索引写 | [`waitgroup-aggregate`](../../waitgroup-aggregate/) |
| sync.Once | atomic.Load + Mutex 双重检查 | [`once`](../../once/) |
| 并发计数器 | Mutex / atomic / 单 goroutine+channel | [`concounter`](../../concounter/) |
| 带过期缓存 | map+RWMutex + 惰性删除 + 后台清理 | [`expire-cache`](../../expire-cache/) |
| sync.Map 缓存 | sync.Map + LoadOrStore 防击穿 | [`syncmap-cache`](../../syncmap-cache/) / [`syncmap-expire-cache`](../../syncmap-expire-cache/) |
| singleflight | call struct + WaitGroup 通知等待者 | [`singleflight`](../../singleflight/) |

## 全部代码清单（17 道）

```
interview/
├── producer-consumer/          01 生产者-消费者
├── print-odd-even/             02 交替打印奇偶数
├── print-abc/                  03 三个 goroutine 轮流打印 A/B/C
├── semaphore/                  04 channel 实现信号量
├── goroutine-pool/             05 手写固定大小协程池
├── fan-in/                     06 fan-in 合并多个 channel
├── conn-pool/                  07 channel 版连接池
├── timeout-select/             08 select + context 超时控制
├── context-timeout/            09 context 带超时的并发任务
├── errgroup-timeout/           10 errgroup 风格并发
├── waitgroup-aggregate/        11 WaitGroup 并行任务聚合
├── once/                       12 手写 sync.Once
├── concounter/                 13 并发安全计数器
├── expire-cache/               14 带过期时间的并发缓存
├── syncmap-cache/              15 sync.Map 线程安全缓存
├── syncmap-expire-cache/       16 sync.Map 带过期缓存 + LoadOrStore
└── singleflight/               17 singleflight 防缓存击穿
```
