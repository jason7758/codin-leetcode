# 第 03 章 · 映射 map 的底层原理与并发取舍

> 对应复习册章节：**第一篇 · 语言基石 · 03 映射 map 的底层原理与并发取舍**

## 并发安全三种方案对比

| 方案 | 读性能 | 写性能 | 适用场景 |
|------|--------|--------|---------|
| `sync.Map` | 高（无锁原子读） | 低 | **读多写少**、缓存、key 类型未知 |
| `map + RWMutex` | 中（多个读并行但有开销） | 中 | 读写均衡、key 类型固定 |
| `map + Mutex` | 差（读也要加锁） | 差 | 反面教材 |

## 推荐阅读顺序

1. [`interview/syncmap-cache/`](../../syncmap-cache/) — sync.Map vs map+RWMutex 性能对比
2. [`interview/syncmap-expire-cache/`](../../syncmap-expire-cache/) — sync.Map + 过期时间 + LoadOrStore 防缓存击穿
3. [`interview/expire-cache/`](../../expire-cache/) — map + RWMutex 版带过期缓存（对比参考）
4. [`interview/singleflight/`](../../singleflight/) — singleflight 防缓存击穿（比 LoadOrStore 更高效，channel 通知等待者）

## 面试追问点

- **sync.Map 内部 read/dirty 双表结构**：读大部分时间在 read 表无锁；写触发 dirty 表升级
- **LoadOrStore 的作用**：key 存在返回已有值，不存在存入并返回新值，配合占位 + 轮询可做缓存击穿防护
- **sync.Map 不能存 nil value**：Load 会把 nil 当成不存在

---

## LeetCode 实战

### [451. Sort Characters By Frequency（根据字符出现频率排序）](../../../problems/0451-sort-characters-by-frequency/)

| 项目 | 内容 |
|------|------|
| LeetCode 原题 | https://leetcode.cn/problems/sort-characters-by-frequency/ |
| 本地题目说明 | [`problems/0451-sort-characters-by-frequency/README.md`](../../../problems/0451-sort-characters-by-frequency/README.md) |
| 核心考点 | `map[rune]int` 做频率统计、`[]int` vs `map` 的选择 |
| 与第 01 章的交叉 | 频率统计必须用 `for _, r := range s`（rune 级遍历），见 [第 01 章字符串索引](../01-string-byte-rune/README.md) |

**`map[rune]int` 在这道题里的角色：**

```go
freq := make(map[rune]int)  // key = 字符(rune), value = 出现次数
for _, r := range s {
    freq[r]++  // 第一次看到这个 rune 自动初始化为 0，然后 ++
}
```

**`[]int` vs `map[rune]int` 怎么选：**

| 条件 | 选 `[]int` | 选 `map[rune]int` |
|------|-----------|------------------|
| 题目说"只有 ASCII" | ✅ 快很多 | 慢 |
| 可能有中文/emoji | ❌ 越界/算错 | ✅ 天然支持 |
| 数组开多大 | 128（ASCII）或 256（扩展 ASCII） | 不需要预先分配 |
| 时间复杂度 | O(n) | O(n)（哈希表平均） |
| 空间复杂度 | O(1)（固定 128/256 个） | O(k)（k 是不同字符数） |

**进阶：桶排序把 O(n log n) 降到 O(n)**

map 统计完频率后，不要直接 sort，而是把 rune 按频率**放进桶**：

```go
// buckets[i] = 出现 i 次的所有 rune
buckets := make([][]rune, maxFreq+1)
for r, c := range freq {
    buckets[c] = append(buckets[c], r)
}
// 从高到低遍历桶，每个桶里的 rune 重复 count 次
```

桶排序不依赖 map 的排序特性，所以这道题其实是 map + 排序 的组合考点。

### [387. First Unique Character（字符串中的第一个唯一字符）](../../../problems/0387-first-unique-character/)

| 项目 | 内容 |
|------|------|
| LeetCode 原题 | https://leetcode.cn/problems/first-unique-character-in-a-string/ |
| 本地题目说明 | [`problems/0387-first-unique-character/README.md`](../../../problems/0387-first-unique-character/README.md) |
| 核心考点 | `map[rune]int` / `[26]int` 频率统计、**map 遍历无序**这个致命特性 |
| 与第 01 章的交叉 | 遍历字符串拿正确的 byte 偏移，见 [第 01 章字符串索引](../01-string-byte-rune/README.md) |

**这道题对 map 知识点的特殊要求：**

```go
// ❌ 错误写法：用 map 遍历找第一个唯一的
for r, c := range count {       // map 遍历无序！
    if c == 1 {
        return ...  // 返回的不是原始顺序中的第一个
    }
}

// ✅ 正确写法：必须用原始字符串遍历
for i, r := range s {           // 原始顺序
    if count[r] == 1 {
        return i  // i 就是 byte 下标，正好是题目要的
    }
}
```

**ASCII 限定版为什么用 `[26]int` 而不是 `map[rune]int`：**

```go
// 数组版：O(1) 访问，比 map 快
count := [26]int{}
for i := 0; i < len(s); i++ {
    count[s[i]-'a']++  // 'l'-'a'=11，直接算下标
}

// map 版：也能跑，但常数因子大
count := make(map[rune]int)
for _, r := range s {
    count[r]++
}
```

**什么时候必须用 map：** 题目没说"只有小写字母"——可能有大写、数字、中文、emoji。此时 `[26]int` 不够，`map[rune]int` 通吃。

**387 和 451 联合考了 map 的两个核心用法：**

| 题目 | map 扮演的角色 |
|------|---------------|
| **387** | 统计后**按原始顺序查**（遍历原始串），map 只是查字典 |
| **451** | 统计后**排序**（map → pair 切片 → sort），map 是数据源 |

### [3. Longest Substring Without Repeating（无重复字符的最长子串）](../../../problems/0003-longest-substring-without-repeating/)

| 项目 | 内容 |
|------|------|
| LeetCode 原题 | https://leetcode.cn/problems/longest-substring-without-repeating-characters/ |
| 本地题目说明 | [`problems/0003-longest-substring-without-repeating/README.md`](../../../problems/0003-longest-substring-without-repeating/README.md) |
| 核心考点 | **map[rune]int 存"字符 → 最近一次出现位置"**（不是频率！）、滑动窗口收缩条件、left 收缩时判断 `lastIndex >= left` |
| 与第 01 章的交叉 | 窗口长度用 byte 数还是 rune 数，见 [第 01 章字符串索引](../01-string-byte-rune/README.md) |

**这道题和 387/451 对 map 的使用完全不同：**

```
387 的 map:  map[rune]int { 'l': 1, 'e': 3, 't': 1, ... }   ← 存出现次数
451 的 map:  map[rune]int { 'c': 1, 'r': 1, 't': 1, ... }   ← 存出现次数
003 的 map:  map[rune]int { 'a': 3, 'b': 4, 'c': 5 }         ← 存最近出现的下标位置！
```

**003 题 map 的特殊用法：**

```go
// 关键：left 收缩条件
if lastIndex, ok := lastPos[r]; ok && lastIndex >= left {
    left = lastIndex + 1  // 只收缩到重复字符之后
}

// 关键：只记录"最近一次"的位置
lastPos[r] = right  // 每次 right 走过都覆盖，只保留最新下标
```

**为什么必须存位置而不是频率？** 因为滑动窗口收缩时需要知道"重复字符在窗口内的精确位置"才能把 left 跳到正确的位置。如果只存频率，你知道"重复了"但不知道"在哪重复的"，left 只能一格一格挪，O(n²)。

**三题 map 用法对比：**

| 题目 | map 存什么 | 遍历几次 | map 的角色 |
|------|-----------|---------|-----------|
| **387** | count（出现次数） | 2 次 | 查字典："这个字符出现了几次" |
| **451** | count（出现次数） | 1 次 + sort | 数据源：转换成 pair 切片排序 |
| **003** | **lastIndex（最近下标）** | **1 次** | **滑动窗口收缩锚点："重复字符在哪"** |

### [手写 LRU 缓存（map + 双向链表）](../../lru-cache/)

| 项目 | 内容 |
|------|------|
| 代码 | [`interview/lru-cache/main.go`](../../lru-cache/main.go) |
| 说明 | [`interview/lru-cache/README.md`](../../lru-cache/README.md) |
| 核心考点 | **map 负责 O(1) 定位，双向链表负责 O(1) 维护顺序**、节点必须存 key、`Get` 也要刷新顺序 |
| 关联 LeetCode | [146. LRU 缓存](https://leetcode.cn/problems/lru-cache/)（Medium）· [460. LFU 缓存](https://leetcode.cn/problems/lfu-cache/)（Hard） |

**这是第 03 章最值钱的一道题——它回答了"map 单独用不够，那该配什么"这个问题：**

```
map 的优点：按 key 定位 O(1)        map 的缺点：完全没有顺序概念
链表的优点：增删 + 维护顺序 O(1)     链表的缺点：按 key 查找 O(n)
        ↓ 组合起来
map[key] = *listNode  →  定位和顺序都变成 O(1)
```

**map 存的是"指针"而不是"值"，这是关键设计：**

| 题 | map 的 value | 为什么 |
|----|-------------|--------|
| 387 / 451 | `int`（次数） | 只需要读数值 |
| 003 | `int`（下标） | 只需要读位置 |
| **LRU** | **`*node`（链表节点指针）** | **需要靠它直接跳到链表节点上做增删，不能只读** |

**LRU 里 map 的三个高频错误：**

```go
// ❌ 错误 1：节点不存 key，淘汰时删不掉 map
delete(c.items, ???)          // 拿不到 key

// ❌ 错误 2：先判容量再判 key 是否存在
if c.ll.Len() >= c.capacity { c.evict() }   // 更新已有 key 时白白淘汰一个无辜的
if el, ok := c.items[key]; ok { ... }

// ❌ 错误 3：只锁 map 不锁链表
c.mu.Lock(); el := c.items[key]; c.mu.Unlock()
c.ll.MoveToFront(el)          // DATA RACE：map 和链表是一体的
```

**缓存系列三题的分工（第 03 章主线）：**

| 题目 | 并发方案 | 淘汰策略 | 适用场景 |
|------|---------|---------|---------|
| [syncmap-cache](../../syncmap-cache/) | `sync.Map` | ❌ 无 | 读多写少、key 永不过期 |
| [expire-cache](../../expire-cache/) | `map + RWMutex` | ⏰ 按时间过期 | 数据有时效性（如配置、token） |
| [**lru-cache**](../../lru-cache/) | `map + Mutex` | 📊 按访问顺序 | 内存有限、要做容量控制的缓存 |

