# map 常见错误

关联题目：并发安全计数器、带过期缓存、缓存击穿

---

## 1. 普通 map 并发读写 → 直接 panic

```go
var m = make(map[string]int)

// 同时读写
go func() { m["a"] = 1 }()
go func() { fmt.Println(m["a"]) }()
// panic: concurrent map read and map write
```

**正确做法（三种）：**

| 方式 | 适用场景 |
|------|---------|
| `map + sync.RWMutex` | 读写比例均衡、key 类型已知 |
| `sync.Map` | 读多写少、缓存场景 |
| `map + sync.Mutex` | 写多或复合操作 |

---

## 2. sync.Map 存的值是 interface{}，类型断言要小心

**错误代码：**
```go
var m sync.Map
m.Store("count", 42)
v, ok := m.Load("count")
fmt.Println(v + 1) // ❌ 编译器报错：v 是 interface{} 不能直接 + 1
```

**正确姿势：**
```go
v, ok := m.Load("count")
if ok {
    count := v.(int) // ✅ 类型断言
    fmt.Println(count + 1)
}
```

**类型断言还能写成安全形式：**
```go
if count, ok := v.(int); ok {
    // 类型匹配，count 是 int
} else {
    // 类型不匹配
}
```

---

## 3. sync.Map 不能存 nil → Load 时会当成不存在

```go
var m sync.Map
m.Store("key", nil)     // 存 nil
v, ok := m.Load("key")
// ok = false！v 是 nil
```

**原因：** sync.Map 内部用 `val == nil` 来判断 key 是否存在。

**解决办法：** 用特殊值或指针包装。
```go
type sentinel struct{}
var nilValue = &sentinel{}

m.Store("key", nilValue)
// Load 时判断 v == nilValue
```

---

## 4. LoadOrStore 的语义没搞清楚

```go
actual, loaded := m.LoadOrStore("key", newValue)
// loaded=true  → actual 是旧值，newValue 被丢弃
// loaded=false → actual 就是 newValue，它被存入了 map
```

**防缓存击穿的正确姿势：**
```go
func getOrCompute(key string, compute func() Value) Value {
    // 先尝试占位
    placeholder := struct{}{}
    actual, loaded := cache.LoadOrStore(key, placeholder)
    if loaded {
        // 已经有人在算了，等它结果（这里简化处理）
        return actual.(Value)
    }

    // 我是第一个，去算
    val := compute()
    cache.Store(key, val) // 把占位替换成真实值
    return val
}
```

---

## 5. 并发场景下用 `for range map` → panic

```go
var m = make(map[int]int)

// 同时遍历 + 写入
go func() {
    for k := range m { // ❌ 遍历过程中如果被其他 goroutine 写入就 panic
        fmt.Println(k)
    }
}()
go func() { m[1] = 1 }()
```

**正确做法：** 要么用 `sync.Map.Range()`，要么加锁。
```go
mu.RLock()
for k, v := range m {
    // ...
}
mu.RUnlock()
// 或者
syncMap.Range(func(k, v interface{}) bool {
    // ...
    return true
})
```

---

## 6. sync.Map 的 Range 性能问题

sync.Map 的 Range 不是 O(n)。它内部有 read 和 dirty 两个 map，当 dirty 积累到一定量时会把 dirty 合并到 read（这一步是**线性扫描**）。

**不要把 sync.Map 当通用 map 用。** 只在**读多写少、key 集合相对稳定**的场景下用。如果频繁写，`map + Mutex` 可能性能更好。

---

## 7. 过期缓存的惰性删除 + 后台清理缺一不可

**只有惰性删除（Get 时才删过期项）：**
- ✅ 简单，不需要后台 goroutine
- ❌ 冷 key 永远留在 map 里，内存泄漏

**只有后台清理（定时扫）：**
- ✅ 内存及时回收
- ❌ 清理期间持写锁，阻塞其他读写操作

**最佳实践：两者结合。** 后台清理低频执行（如 5s / 1min），Get / Range 时顺便删过期项。

---

## 8. 不要用 map 存 goroutine

```go
// ❌ 不好：goroutine 被当成 map 的 value 管理
var tasks = make(map[int]chan struct{})
```

goroutine 的生命周期应该用 WaitGroup / errgroup / context 来管理，不要把 goroutine 本身当数据存进 map。map 应该存**业务数据**，不存**并发原语**。
