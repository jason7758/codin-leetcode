# Go 面试代码库

> 对应复习册：[《Go 面试系统复习册》](https://workbuddy.link/p/vQi9L4GqkGYfzdNBMPffo6)
>
> 本目录按**复习册章节**归类已实现的 19 道面试手写题，并关联 LeetCode 题目与易错点代码。

---

## 📚 按复习册章节索引（推荐复习顺序）

### 第一篇 · 语言基石

| 章节 | 已实现题目 | 易错点代码 | LeetCode |
|------|-----------|-----------|----------|
| **01 字符串、byte 与 rune** | ✅ [UTF-8 安全字符串操作](string-rune-safe/) | ✅ `mistakes/code/string-byte-vs-rune/` | ✅ [125](../problems/0125-valid-palindrome/) · [344](../problems/0344-reverse-string/) · [387](../problems/0387-first-unique-character/) · [451](../problems/0451-sort-characters-by-frequency/) · [3](../problems/0003-longest-substring-without-repeating/) |
| **03 映射 map 的并发取舍** | ✅ [sync.Map 缓存](syncmap-cache/) · [带过期缓存](syncmap-expire-cache/) · [**手写 LRU 缓存**](lru-cache/) | — | — |

### 第二篇 · 并发编程

| 章节 | 已实现题目 | 核心模式 |
|------|-----------|---------|
| **08 goroutine 与 GMP** | ✅ [固定大小协程池](goroutine-pool/) | chan Task + worker 池 |
| **09 channel 深度剖析** | ✅ [生产者-消费者](producer-consumer/) · [奇偶数交替](print-odd-even/) · [ABC 接力](print-abc/) · [信号量](semaphore/) · [fan-in 合并](fan-in/) · [连接池](conn-pool/) | 无缓冲令牌 / 有缓冲限流 / 环形通知 |
| **10 select 与 context** | ✅ [select + time.After](timeout-select/) · [context 并发任务](context-timeout/) · [手写 errgroup](errgroup-timeout/) | 三选一超时 / 链式传播 / 全组取消 |
| **11 sync 包全家桶** | ✅ [WaitGroup 聚合](waitgroup-aggregate/) · [sync.Once](once/) · [并发计数器](concounter/) · [singleflight](singleflight/) · [带过期缓存](expire-cache/) | 双重检查锁 / 非锁原子 / call+wg |
| **13 常见并发模式速查** | 👆 前 18 题汇总 | 速查表 + 代码清单 |

### 第三篇 · 运行时与性能

| 章节 | 状态 |
|------|------|
| 14-19 内存/GC/性能分析 | 待补充 |

### 第四篇 · 工程与实践

| 章节 | 状态 |
|------|------|
| 20-21 限流、缓存、分布式 | 部分在 singleflight / expire-cache 中 |

### 第五篇 · 冲刺

| 章节 | 状态 |
|------|------|
| **22 手写代码题总复习** | 👆 19 题全部实现，见 [第 13 章索引](_by-chapter/13-concurrency-patterns/README.md) |

---

## 📁 物理目录结构

```
interview/
├── _by-chapter/                          按复习册章节组织的分类索引（README 链接，无副本）
│   ├── 01-string-byte-rune/README.md
│   ├── 03-map/README.md
│   ├── 08-goroutine/README.md
│   ├── 09-channel/README.md
│   ├── 10-select-context/README.md
│   ├── 11-sync-primitives/README.md
│   └── 13-concurrency-patterns/README.md
│
├── producer-consumer/                    01 生产者-消费者
├── print-odd-even/                       02 交替打印奇偶数
├── print-abc/                            03 三个 goroutine 轮流打印 A/B/C
├── semaphore/                            04 channel 实现信号量
├── goroutine-pool/                       05 手写固定大小协程池
├── fan-in/                               06 fan-in 合并多个 channel
├── conn-pool/                            07 channel 版连接池
├── timeout-select/                       08 select + context 超时控制
├── context-timeout/                      09 context 带超时的并发任务
├── errgroup-timeout/                     10 errgroup 风格并发
├── waitgroup-aggregate/                  11 WaitGroup 并行任务聚合
├── once/                                 12 手写 sync.Once
├── concounter/                           13 并发安全计数器
├── expire-cache/                         14 带过期时间的并发缓存
├── syncmap-cache/                        15 sync.Map 线程安全缓存
├── syncmap-expire-cache/                 16 sync.Map 带过期缓存 + LoadOrStore
├── singleflight/                         17 singleflight 防缓存击穿
├── lru-cache/                            18 手写 LRU 缓存（map + 双向链表）
└── string-rune-safe/                     19 UTF-8 安全字符串操作（截断/反转/子串）
```

---

## 🔗 关联目录

| 目录 | 作用 |
|------|------|
| `mistakes/code/` | Go 语法易错点的**可运行演示代码**（string-byte-vs-rune 等） |
| `mistakes/*.md` | 易错点速记清单，50+ 个坑 |
| `problems/` | LeetCode 题目 + 单元测试 + 题目说明 README |

---

## 复习流程建议

1. **先看** `_by-chapter/` 下对应章节的 README，知道这章覆盖哪些知识点
2. **再跑** 对应的面试题代码 `go run ./interview/xxx/`，观察输出
3. **写 LeetCode** 时如果涉及 Go 特有语法（比如回文串的 Unicode），对照章节 README 里的链接复习
4. **踩坑了** 去 `mistakes/code/` 看可运行的错误示例，加深印象
