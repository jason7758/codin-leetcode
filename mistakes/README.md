# Go 面试题常见错误汇总

按知识点分类整理，从 interview/ 目录下各题目中提取。建议每道面试题做完后把自己踩过的坑补充到对应文件。

| 文件 | 覆盖知识点 | 关联题目 |
|------|-----------|---------|
| [channel-常见错误.md](channel-常见错误.md) | channel 使用的各种坑 | 生产者消费者、打印奇偶、打印ABC、信号量、协程池、连接池、fan-in、select |
| [waitgroup-常见错误.md](waitgroup-常见错误.md) | WaitGroup 的正确用法 | WaitGroup 聚合、生产者消费者 |
| [context-常见错误.md](context-常见错误.md) | context 取消 / 超时 | select+context 超时、errgroup、context 并发 |
| [map-常见错误.md](map-常见错误.md) | map + sync.Map 的坑 | 并发安全计数器、带过期缓存、缓存击穿 |
| [goroutine-常见错误.md](goroutine-常见错误.md) | goroutine 生命周期管理 | 协程池、errgroup、扇入扇出 |
| [once-常见错误.md](once-常见错误.md) | sync.Once 双重检查锁 | 手写 Once |
| [atomic-常见错误.md](atomic-常见错误.md) | 原子操作 | 并发安全计数器 |
