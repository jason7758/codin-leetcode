# Go 面试题：手写 LRU 缓存

> 对应复习册：第 03 章（map 的使用）· 第 22 章（手写代码题）
>
> 代码：[main.go](main.go) · 运行：`go run ./interview/lru-cache/`

---

## 一、题目描述

设计一个 **LRU（Least Recently Used，最近最少使用）缓存**，支持两个操作：

| 操作 | 说明 |
|------|------|
| `Get(key)` | 存在则返回 value，并把该项标记为"最近使用"；不存在返回 `not found` |
| `Put(key, value)` | 写入/更新。**容量满时，淘汰最久未使用的那个** |

**要求：`Get` 和 `Put` 都必须是 O(1)。**

再加两条工程要求（面试常追问）：

- 并发安全（多个 goroutine 同时读写）
- 容量为 0 或负数时不缓存任何东西

---

## 二、为什么不能用普通 map 或 slice？

| 方案 | Get | Put | 问题 |
|------|-----|-----|------|
| `map[string]int` | O(1) | O(1) | **没法知道谁是"最久未使用"** —— map 遍历无序，且没有时间顺序信息 |
| `[]pair` 数组 | O(n) 查找 | O(n) | 查找是线性的；而且标记"最近使用"要移动元素 |
| `map` + `[]key` 顺序表 | O(1) 查 | **O(n)** 更新顺序 | 每次访问都要把 key 从数组中间挪到末尾，O(n) |
| **`map` + 双向链表** | **O(1)** | **O(1)** | ✅ 唯一同时满足两个 O(1) 的方案 |

**核心矛盾：** map 擅长"按 key 快速定位"，但不擅长"维护顺序"；链表擅长"O(1) 增删 + 维护顺序"，但不擅长"按 key 查找"。**两者组合起来各取所长。**

---

## 三、核心数据结构

```
          map（哈希表）                        双向链表
  ┌──────────────────────┐        ┌──────────────────────────────┐
  │ key ──▶ 节点指针      │        │  head ⇄ [A] ⇄ [C] ⇄ [B] ⇄ tail│
  │ "a" ──▶ &node(a)     │───────▶│         ↑        ↑        ↑   │
  │ "b" ──▶ &node(b)     │        │      最近使用        最久未使用│
  │ "c" ──▶ &node(c)     │        │      (删除/淘汰都在这两头)     │
  └──────────────────────┘        └──────────────────────────────┘
```

- **链表头部** = 最近使用过
- **链表尾部** = 最久未使用 → **淘汰永远删尾部**
- **map 存 `key → 节点指针`**，让"找到节点"变成 O(1)，不用从头遍历链表

### 三个基本动作

| 动作 | 做法 | 复杂度 |
|------|------|--------|
| `Get(key)` 命中 | map 找到节点 → 摘下 → 插到链表头 | O(1) |
| `Put` 新 key | 插到链表头 + 写 map；若满了先删尾部 | O(1) |
| `Put` 已有 key | 改节点里的 value + 移到链表头 | O(1) |

---

## 四、两种写法

### 方式一：`container/list` 标准库版

用 Go 标准库的双向链表，代码短，面试时能 5 分钟写完。

```go
type entry struct {
    key   string
    value int
}

type LRUCache struct {
    mu       sync.Mutex
    capacity int
    ll       *list.List               // 头 = 最近使用
    items    map[string]*list.Element // key → 链表节点
}
```

关键调用：

- `ll.MoveToFront(el)` —— 命中后提到最前
- `ll.PushFront(...)` —— 新元素插到最前
- `ll.Back()` —— 拿到最久未使用的（尾部）来淘汰
- `ll.Remove(back)` —— 从链表摘掉

### 方式二：手写双向链表版（面试真正要写的）

加 **head / tail 两个哨兵节点**，省掉大量 `nil` 判断：

```
head ⇄ [真实节点1] ⇄ [真实节点2] ⇄ ... ⇄ tail
 ↑                                        ↑
哨兵                                    哨兵
```

两个原子操作：

```go
// 摘掉节点 n
func (l *LRU) remove(n *node) {
    n.prev.next = n.next
    n.next.prev = n.prev
}

// 把 n 插到头部
func (l *LRU) pushFront(n *node) {
    n.prev = l.head
    n.next = l.head.next
    l.head.next.prev = n
    l.head.next = n
}
```

有了哨兵：

- 链表空了 `head.next == tail`，不用判断 `head == nil`
- 插到头部时 `l.head.next` 永远合法，不用特判空链表
- 摘节点时 `n.prev` / `n.next` 永远非 nil，不用特判首尾

**这 8 行是整道题的核心，必须能默写。**

---

## 五、复杂度

| 维度 | 复杂度 | 说明 |
|------|--------|------|
| `Get` | **O(1)** | map 定位 + 链表摘/插 |
| `Put` | **O(1)** | 同上，最坏也只是删一个尾节点 |
| 空间 | **O(capacity)** | map 和链表各存一份引用（节点只有一份） |

---

## 六、常见坑（面试高频扣分点）

### 坑 1：链表节点里忘了存 key —— 淘汰时删不掉 map

```go
// ❌ 节点只存 value，淘汰时拿不到 key
type node struct { value int; prev, next *node }
oldest := l.tail.prev
delete(l.cache, ???)   // 不知道 key 是什么，只能 O(n) 反查

// ✅ 节点必须带 key
type node struct { key, value int; prev, next *node }
delete(l.cache, oldest.key)
```

**这是最经典的错误。** 双向链表节点的 `prev` 指针只能帮你找到前一个节点，**不能反推 map 里的 key**。

### 坑 2：`Put` 已存在的 key 时误当成新增

```go
// ❌ 没判断 key 是否已存在
l.cache[key] = newNode       // map 覆盖了，但旧节点还挂在链表上 → 内存泄漏 + 链表长度虚高
```

正确做法：**已存在就只改 value + moveToFront，不要新建节点**。

### 坑 3：先判断"满了"再判断"key 已存在"

```go
// ❌ 顺序反了：更新已有 key 时不该触发淘汰
if l.size >= l.capacity {
    evict()          // key 本来就在缓存里，白白淘汰了一个无辜的
}
if n, ok := l.cache[key]; ok { ... }
```

正确顺序：**先查 key 是否存在（存在就走更新分支，不涉及容量），不存在才考虑淘汰。**

### 坑 4：`Get` 时忘了刷新顺序

```go
// ❌ 只返回值，不移动节点 → LRU 变成了 FIFO
func (c *LRUCache) Get(key string) (int, bool) {
    el, ok := c.items[key]
    if !ok { return 0, false }
    return el.Value.(*entry).value, ok   // 少了 MoveToFront！
}
```

**`Get` 也算"使用"**，必须把节点移到链表头。少了这一句，整个算法就退化成 FIFO 了。

### 坑 5：并发安全只锁了 map，忘锁链表

```go
// ❌ 锁粒度不够：map 操作在锁内，链表操作跑出去了
c.mu.Lock()
el, ok := c.items[key]
c.mu.Unlock()
c.ll.MoveToFront(el)   // DATA RACE！另一个 goroutine 可能同时在改链表
```

map 和链表是**一体**的，必须放在同一个临界区里。

### 坑 6：容量为 0 时没做保护

```go
c := NewLRUCache(0)
c.Put("a", 1)   // 没有保护的话：先 PushFront 再判断容量 → 缓存里凭空多了一条
```

必须先判 `capacity <= 0` 直接 return。

---

## 七、运行输出

```
===== 方式一：container/list 版，容量 2 =====
put(a,1)   → keys=[a]
put(b,2)   → keys=[b a]
get(a)     → value=1, ok=true （a 变成最近使用）keys=[a b]
put(c,3)   → keys=[c a] （b 被淘汰）
get(b)     → ok=false （已被淘汰）

===== 方式二：手写双向链表版，容量 3 =====
put 1,2,3     → keys=[3 2 1]
get(1)        → 100, keys=[1 3 2] （1 提到最前）
put(4,400)    → keys=[4 1 3] （2 被淘汰）
put(1,111)    → keys=[1 4 3] len=3 （更新而非新增）

===== 并发访问 =====
16 个 goroutine × 500 次读写完成，最终缓存条数 = 64（上限 64）
是否没超过容量: true
```

> `keys` 列表是**从最近使用到最久未使用**的顺序，最右边的就是下一个将被淘汰的。

验证并发安全：

```bash
go run -race ./interview/lru-cache/
```

没有任何 `WARNING: DATA RACE` 输出即为通过。

---

## 八、面试追问（按难度排序）

**Q1：为什么用双向链表而不是单向链表？**

单向链表摘一个节点需要它的**前驱**，而从头找前驱是 O(n)。`Get` 命中后要把节点移到头部，需要"摘掉 + 插头"两步，都必须 O(1)，所以必须能拿到 `prev`。

**Q2：为什么节点里要存 key？**

淘汰尾部节点时，要 `delete(map, key)`。而 `node` 只有 `prev/next` 指针，**反推不出 map 的 key**。这是最容易漏的一点。

**Q3：head/tail 哨兵节点有什么用？**

省掉空链表、首节点、尾节点的边界判断。没有哨兵的话，`remove` 和 `pushFront` 里要写 4~6 个 `if n.prev == nil` 之类的特判，代码翻倍还容易错。

**Q4：LRU 有什么缺点？**

- **缓存污染**：一次性扫描大量冷数据，会把热点全挤出去（业界常用 **LRU-K** 或 **2Q** 解决）
- **突发流量**：短时间大量新 key 涌入，命中率骤降
- 需要**加锁**，高并发下锁竞争严重

**Q5：怎么优化并发性能？**

| 方案 | 思路 |
|------|------|
| 分段锁（sharded） | 按 key 哈希分成 N 个独立的小 LRU，每个一把锁（如 `groupcache`） |
| 读写锁 | 读多写少时 `RWMutex` 有收益，但 `Get` 要 moveToFront 算写操作，收益有限 |
| 无锁 + 近似算法 | 用 CLOCK / 二次机会算法，牺牲精确性换吞吐 |

**Q6：`expire-cache`（带过期时间的缓存）和 LRU 怎么结合？**

两层淘汰：

1. **惰性淘汰**：`Get` 时发现已过期 → 删除并返回 miss
2. **容量淘汰**：超过容量 → 按 LRU 删尾部

工业级实现（如 `bigcache`、`freecache`）还要考虑分片、避免 GC 压力（用 `[]byte` 环形缓冲代替 map+链表）。

**Q7：`sync.Map` 能实现 LRU 吗？**

不能直接实现。`sync.Map` 只保证并发安全，**不维护访问顺序**，`Range` 遍历也是无序的。要维护 LRU 顺序，必须自己加一层链表 + 锁。

---

## 九、关联内容

| 内容 | 关系 |
|------|------|
| [expire-cache](../expire-cache/) | 带过期时间的缓存（`map` + `RWMutex` + 定时清理），本题的姊妹题 |
| [syncmap-cache](../syncmap-cache/) | `sync.Map` 版缓存，**没有淘汰策略**，适合读多写少 |
| [singleflight](../singleflight/) | 防缓存击穿，常和 LRU 缓存配合使用 |
| [第 03 章 map 索引](../_by-chapter/03-map/README.md) | map 的底层原理与并发取舍 |
| LeetCode [146. LRU 缓存](https://leetcode.cn/problems/lru-cache/) | 官方题目，本题就是它的 Go 实现 |
| LeetCode [460. LFU 缓存](https://leetcode.cn/problems/lfu-cache/) | 进阶版：按**访问频率**淘汰，难度 Hard |
