# 387. First Unique Character in a String（字符串中的第一个唯一字符）

> LeetCode 链接：https://leetcode.cn/problems/first-unique-character-in-a-string/
>
> 本题难度：简单
>
> 涉及知识点：哈希表、字符串遍历、Unicode/UTF-8 字节偏移 vs rune 下标

## 题目描述

给定一个字符串 `s` ，找到它的**第一个不重复的字符**，并返回该字符的下标。如果不存在，返回 `-1`。

## 示例

### 示例 1

```
输入: s = "leetcode"
输出: 0
解释: 'l' 是第一个不重复的字符，下标为 0
```

### 示例 2

```
输入: s = "loveleetcode"
输出: 2
解释: 'v' 是第一个不重复的字符，下标为 2
```

### 示例 3

```
输入: s = "aabb"
输出: -1
解释: 所有字符都重复
```

### 示例 4：含 Unicode

```
输入: s = "你好你世"
输出: 3（'世' 第一次出现且唯一，返回它的下标）
注意：如果返回 byte 偏移，'世' 在 "你好你世" 中的 byte 偏移是 6；
      如果返回 rune 下标，'世' 是第 3 个 rune（下标 3）
      LeetCode 原题只考虑 ASCII，返回 byte 下标即可
```

## 提示

- `1 <= s.length <= 10^5`
- `s` 只包含**小写英文字母**（原题限定）
- **扩展版**：支持 Unicode 字符，返回哪个下标？（面试常追问）

---

## 核心思路

### 三步走框架

```
1. 遍历字符串 → 统计每个字符出现次数（哈希表）
2. 再次遍历字符串 → 找到第一个 count == 1 的字符
3. 返回它的下标（找不到返回 -1）
```

### 关键点：为什么要遍历两次？

```
第一次遍历：只管"统计"，不管顺序
第二次遍历：按原始顺序找第一个唯一的
```

如果用有序 map 或先排序再找，都是错的——**顺序信息只在原始遍历中才有**。

### ASCII 限定版（原题）

可以用数组代替 map，更快：

```go
func FirstUniqChar(s string) int {
    // 只有 26 个小写字母，用数组比 map 快
    count := [26]int{}
    for i := 0; i < len(s); i++ {  // 直接 s[i]，ASCII 没问题
        count[s[i]-'a']++
    }
    for i := 0; i < len(s); i++ {
        if count[s[i]-'a'] == 1 {
            return i  // 返回 byte 下标
        }
    }
    return -1
}
```

### Unicode 支持版（扩展）

必须用 `for range` + `map[rune]int`，**同时记录 byte 偏移**：

```go
func FirstUniqChar(s string) int {
    count := make(map[rune]int)
    // 第一次遍历：用 rune 统计频率
    for _, r := range s {
        count[r]++
    }
    // 第二次遍历：用 byte 偏移找第一个唯一的，返回原始下标
    for i, r := range s {  // i 是 byte 偏移，r 是 rune
        if count[r] == 1 {
            return i  // 返回 byte 下标（和原题语义一致）
        }
    }
    return -1
}
```

---

## 复杂度分析

| 维度 | 复杂度 |
|------|--------|
| 时间 | O(n)（两次遍历，2n 仍是 O(n)） |
| 空间 | O(1)（ASCII 数组固定 26 个）或 O(k)（Unicode map，k 是不同字符数） |

---

## 本题对应的 Go 知识点

| 知识点 | 为什么重要 | 关联复习章节 |
|--------|-----------|-------------|
| `s[i]` vs `for range s` | ASCII 直接 `s[i]` 没问题，Unicode 必须 rune 遍历 | **第 01 章 · 字符串、byte 与 rune** |
| `[26]int` vs `map[rune]int` | 小范围固定 key → 数组最快；key 类型未知 → map | **第 03 章 · map 的底层原理** |
| `for i, r := range s` 中 i 是 byte 偏移 | 找到唯一 rune 后要返回原始下标，正好就是 range 的 i | **第 01 章** |

---

## 常见坑

| 坑 | 错误代码 | 后果 |
|----|---------|------|
| 用 byte 遍历统计 Unicode | `for i := 0; i < len(s); i++ { count[s[i]]++ }` | 中文/emoji 被拆碎，一个 rune 被算成多个 byte |
| 用有序 map 按插入顺序找 | `first := range orderedMap` 取第一个 count==1 的 | map 遍历无序！不是原始顺序 |
| 遍历 `len(count)` 而不是原始串 | `for c, v := range count { if v == 1 { return ... } }` | 拿到的是 map 遍历顺序，不是字符串中出现的顺序 |
| Unicode 版返回 rune 下标 | 想返回"第几个字符" | LeetCode 原题返回 byte 下标，和 `s.length` 对齐 |

---

## 关联 LeetCode 题目

| 题号 | 题目 | 关系 |
|------|------|------|
| **451** | 根据字符出现频率排序 | 同是频率统计，遍历顺序决定结果 |
| **125** | 验证回文串 | 同样涉及 rune + byte 偏移的 Unicode 处理 |
| **796** | 旋转字符串 | 字符串查找变种 |

---

## 进阶挑战

1. 手写一个 `FirstUniqChar` 支持 Unicode 且返回 **rune 下标**（不是 byte 偏移）
2. 如果要求 **O(1) 额外空间**（不能用 map/数组），怎么做？（提示：两次遍历 + 标记位）
3. 流式处理：字符串是源源不断进来的，怎么实时报告"当前第一个唯一字符"？（面试高级题）
