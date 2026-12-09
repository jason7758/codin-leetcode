# 第 08 章 · goroutine 与 GMP 调度模型

> 对应复习册章节：**第二篇 · 并发编程 · 08 goroutine 与 GMP 调度模型**

## 推荐代码

1. [`interview/goroutine-pool/`](../../goroutine-pool/) — 手写固定大小协程池
   - 核心结构：`chan Task` 做任务队列 + 多个 worker goroutine + `for range` 取任务
   - Stop 流程：`close(tasks)` → 所有 worker range 退出 → `wg.Wait()` 收尾

## 面试追问点

| 问题 | 回答要点 |
|------|---------|
| goroutine 和线程区别 | 栈从几 KB 动态扩到几 MB；切换只需切换 g、m、p 三个结构；百万级 goroutine 不是问题 |
| GMP 分别是什么 | G(goroutine)、M(OS thread)、P(processor，逻辑处理器，0~GOMAXPROCS) |
| G 如何被调度 | P 从自己的 runnable 队列取 G；队列空了去别的 P 偷一半（work stealing）；M 绑定 P 执行 G |
| goroutine 泄漏 | goroutine 阻塞在 channel / 锁 / select 上永远不退出 → pprof goroutine 数持续增长 |
