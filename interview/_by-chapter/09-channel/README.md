# 第 09 章 · channel 深度剖析

> 对应复习册章节：**第二篇 · 并发编程 · 09 channel 深度剖析：hchan 与收发流程**

## 推荐代码（按难度排序）

### 入门：基本收发与阻塞

| 题目 | 目录 | 核心模式 |
|------|------|---------|
| 生产者-消费者（多生产者多消费者） | [`producer-consumer`](../../producer-consumer/) | `pw.Wait() → close(ch) → cw.Wait()` 优雅退出 |
| 交替打印奇偶数（2 goroutine） | [`print-odd-even`](../../print-odd-even/) | 无缓冲 channel 做"令牌"，双协程接力 |
| 轮流打印 A/B/C（3 goroutine） | [`print-abc`](../../print-abc/) | 每个 channel 对应一个 goroutine，环形通知，最后一轮不通知防死锁 |

### 进阶：channel 做控制结构

| 题目 | 目录 | 核心模式 |
|------|------|---------|
| channel 信号量（限流） | [`semaphore`](../../semaphore/) | `make(chan struct{}, N)` 容量 = 最大并发数 |
| fan-in 合并多个 channel | [`fan-in`](../../fan-in/) | 每个输入 channel 一个 goroutine 转发，全部关闭后 close(out) |
| channel 版连接池 | [`conn-pool`](../../conn-pool/) | 带缓冲 channel 容量 = 连接池大小，Get/Put 天然线程安全 |

## 核心知识点

| 知识点 | 结论 |
|--------|------|
| 无缓冲 vs 有缓冲 | 无缓冲：收发必须**同时**准备好；有缓冲：满了才阻塞发送 |
| `close(ch)` 给谁信号 | 给所有**接收者**：range 自动退出，`v, ok := <-ch` 返回 ok=false |
| 谁来 close channel | **发送方**；接收方 close 了再发会 panic |
| 关闭后还能读吗 | ✅ 能，读到剩余数据后 ok=false |
| `ch <- struct{}{}` | 比 `ch <- 0` 省内存（空结构体占 0 字节），做"信号"专用 |

## 面试高频坑

| 坑 | 后果 | 正确做法 |
|----|------|---------|
| 向已关闭 channel 发送 | **panic** | 只有发送方能 close |
| 忘记 close channel | range 永远阻塞 → goroutine 泄漏 | 生产级用 `context` 控制退出 |
| 循环里 `time.After` | 每次新建 timer 不回收 → timer 泄漏 | `time.NewTimer` + `defer Stop()` |
| print-odd-even 里偶数循环只收一次 | 第一轮就**死锁** | 两边必须都有发有收，完全对称 |
