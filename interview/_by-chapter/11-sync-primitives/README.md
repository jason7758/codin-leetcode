# 第 11 章 · 同步原语 sync 包全家桶

> 对应复习册章节：**第二篇 · 并发编程 · 11 同步原语：sync 包全家桶**

## 推荐代码

### WaitGroup

| 题目 | 目录 | 核心模式 |
|------|------|---------|
| WaitGroup 并行任务聚合 | [`waitgroup-aggregate`](../../waitgroup-aggregate/) | Add 在 go 之前、defer Done 在开头、并发写 slice 的坑 |

### Mutex / atomic

| 题目 | 目录 | 核心模式 |
|------|------|---------|
| 并发安全计数器 | [`concounter`](../../concounter/) | 三种方案：Mutex / atomic / 单 goroutine+channel，对比性能 |
| 手写 sync.Once | [`once`](../../once/) | **双重检查锁**：atomic.Load 快路径 + Mutex + 锁内二次检查 |

### 高阶模式

| 题目 | 目录 | 核心模式 |
|------|------|---------|
| 带过期时间的并发缓存 | [`expire-cache`](../../expire-cache/) | map + RWMutex + 惰性删除 + 后台清理 |
| singleflight 防缓存击穿 | [`singleflight`](../../singleflight/) | 一个 key 对应一个 call，wg 等待，只真正查一次 DB |

## WaitGroup 常见坑

| 坑 | 后果 | 正确做法 |
|----|------|---------|
| Add 在 goroutine **内部**调用 | main 可能在 Add 执行前就 Wait 返回 → **丢计数** | Add 在 go func() **之前** |
| Done 没有 defer | panic 时永远阻塞 Wait | `defer wg.Done()` 放在 goroutine **开头** |
| Done 次数 != Add 次数 | 少 → 死锁；多 → panic | 严格匹配 |
| 并发 append slice | DATA RACE → 丢数据/panic | 预分配按索引写 或 Mutex 或 channel 收集 |

## sync.Once 双重检查锁原理

```
G1: 第一次 atomic.Load → 0(没执行过) → 去拿锁
G2: 第一次 atomic.Load → 0(没执行过) → 去拿锁
G1: 拿到锁 → 第二次检查 → 0 → 执行 f → 设置 done=1 → 解锁
G2: 拿到锁 → 第二次检查 → 1 → 跳过 f ← 关键！
```

如果没有锁内第二次检查，G2 进来还会再执行一遍 f。

## singleflight 防缓存击穿

```
50 个 goroutine 同时查 hot-key
  ├─ 第一个进来：创建 call → 存入 map → 释放锁 → 执行 fn（查 DB）
  └─ 剩下 49 个：从 map 查到已有 call → wg.Wait() 等待
fn 完成 → 49 个等待者一起返回结果 → 真正查 DB 只发生 1 次
```
