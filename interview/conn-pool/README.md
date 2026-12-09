# Go 面试题：channel 版连接池

## 题目描述
用带缓冲 channel 实现一个数据库/Redis 风格的连接池：预创建固定数量的连接放入 channel，Get 阻塞取、Put 归还，池耗尽时请求排队。

## 运行
```bash
cd interview/conn-pool
go run main.go
```

## 核心代码讲解

### 1. channel 容量 = 连接池容量

```go
type ConnPool struct {
    ch chan *MockConn
}

func NewConnPool(size int, factory func() (*MockConn, error)) (*ConnPool, error) {
    p := &ConnPool{ch: make(chan *MockConn, size)}
    for i := 0; i < size; i++ {
        conn, err := factory()
        if err != nil { return nil, err }
        p.ch <- conn // 预创建所有连接放入 channel
    }
    return p, nil
}
```

channel 容量 = `size`，初始化时就预建好所有连接。后续 `Get` 就是 `<-ch`，池中满了就阻塞等待。

### 2. Get 和 Put 就是简单的 channel 收发

```go
func (p *ConnPool) Get() *MockConn {
    return <-p.ch    // 池空时阻塞
}

func (p *ConnPool) Put(conn *MockConn) {
    p.ch <- conn     // 池满时阻塞（但正常用不会满）
}
```

**Get 和 Put 都没有加锁**——因为 channel 本身就是线程安全的。这是 channel 的最大优势：天然支持多 goroutine 并发读写。

### 3. 最大并发数天然受限

10 个请求抢 3 个连接，池满了 → channel 缓冲满了 → `Get` 阻塞 → 必须等有人 Put 回来。最大并发数永远 ≤ 池容量。

### 4. 注意：Put 必须调用

```go
conn := pool.Get()
defer pool.Put(conn) // ⚠️ 必须！否则池会永远耗尽
conn.Use()
```

如果忘了 Put，池里的连接永远"丢了"，后续所有 Get 都会阻塞 → **死锁**。这是连接池类代码的经典坑。

## 考察知识点

| 知识点 | 作用 |
|-------|------|
| 带缓冲 channel 做资源池 | channel 容量 = 池容量，Get/Put = 收发 |
| channel 天然线程安全 | 无需 Mutex，多 goroutine 并发读写 OK |
| factory 函数模式 | 连接创建延迟到 NewConnPool 里，用户自定义 |
| defer Put | 确保异常路径也归还连接 |

## 易错点 / 陷阱

| 坑 | 后果 |
|---|------|
| 忘记 Put | 池逐渐耗尽 → 所有 Get 永久阻塞 → **死锁** |
| Put 了已经 Close 的连接 | 连接池里出现"坏连接"，下次 Get 会拿到它 → 业务 panic |
| 没有 Close 连接池的方法 | 连接永远不会被关闭（数据库连接有上限，会耗尽） |
| 没有 Get 超时机制 | 如果某个 goroutine 拿到连接后崩溃，连接丢失但不会归还，后续所有请求都阻塞。生产级应该支持 `GetWithTimeout` |
| channel 容量 = 0（无缓冲） | Get 和 Put 必须**同时**有 goroutine，几乎不可用。必须带缓冲 |

## 面试追问

### Q1: channel 版和 slice + Mutex 版连接池哪个更好？
- **channel 版**：天然线程安全，实现极简，Get/Put 就是 channel 收发
- **slice + Mutex 版**：灵活，支持动态扩缩容、连接健康检查等
- 简单场景 channel 版足够，生产需要更多功能时用 slice + Mutex

### Q2: 如何加上 Get 超时？
用 select + time.After：

```go
func (p *ConnPool) GetWithTimeout(timeout time.Duration) (*MockConn, error) {
    select {
    case conn := <-p.ch:
        return conn, nil
    case <-time.After(timeout):
        return nil, errors.New("get connection timeout")
    }
}
```

### Q3: 生产级连接池还需要什么？
- **Get 超时**（防止永远阻塞）
- **连接健康检查**（拿到连接先 Ping，坏的重建）
- **动态扩缩容**（低负载时减少连接释放资源）
- **池关闭**（优雅关闭时把所有连接 Close 掉）
- **空闲超时回收**（长时间不用的连接主动关掉）
- 参考 `database/sql`、`redis` 客户端自带的连接池实现
