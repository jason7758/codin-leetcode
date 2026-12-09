# 451. Sort Characters By Frequency（根据字符出现频率排序）

> LeetCode 链接：https://leetcode.cn/problems/sort-characters-by-frequency/
>
> 本题难度：中等
>
> 涉及知识点：哈希表、排序（自定义比较器）、字符串处理、Unicode/UTF-8

## 题目描述

给定一个字符串 `s` ，根据字符出现的**频率**对其进行**降序排序**。一个字符出现的次数是它出现在字符串中的次数。

返回**已排序**的字符串。如果有多个字符，它们的频率相同，可以按**任意顺序**排列。

## 示例

### 示例 1

```
输入: s = "tree"
输出: "eert"
解释: 'e' 出现两次，'r' 和 't' 都只出现一次。所以 'e' 必须出现在 'r' 和 't' 之前。相同频率的字符按任意顺序都可以，所以 "eetr" 也是正确答案。
```

### 示例 2

```
输入: s = "cccaaa"
输出: "aaaccc"
解释: 'c' 和 'a' 都出现三次。相同频率时按任意顺序都可以。
```

### 示例 3

```
输入: s = "Aabb"
输出: "bbAa"
解释: 'b' 两次，'A' 和 'a' 各一次。"bbaA" 也是正确答案。注意 'A' 和 'a' 被认为是两个不同的字符。
```

### 示例 4：含 Unicode（全角 + emoji）

```
输入: s = "你好你好世界🎉🎉🎉"
输出: "🎉🎉🎉你你好好世界" 或 "🎉🎉🎉你你好界好世" 等
解释: 🎉 出现 3 次（注意 emoji 可能是 4 字节 rune），你/好各 2 次，世/界各 1 次
```

## 提示

- `1 <= s.length <= 5 * 10^5`
- `s` 由**可打印 ASCII 字符**和 Unicode 字符组成
- 大写字母和小写字母是**不同字符**

---

## 核心思路

### 三步走框架

```
1. 遍历字符串 → 统计每个字符出现的频率（哈希表 / 数组）
2. 根据频率排序（自定义比较器：频率降序，相同频率任意序）
3. 按排序结果重新拼接字符串
```

### 第一步：频率统计

| 做法 | 适用场景 | Go 代码 |
|------|---------|---------|
| `map[rune]int` | **支持 Unicode**（推荐） | `for _, r := range s { freq[r]++ }` |
| `make([]int, 128)` | 仅 ASCII（快，但不支持 Unicode） | `for i := 0; i < len(s); i++ { count[s[i]]++ }` |

### 第二步：排序

Go 标准库 `sort.Slice` 支持自定义比较器：

```go
// 对 rune 切片按频率降序排序
runes := []rune(s)
sort.Slice(runes, func(i, j int) bool {
    if freq[runes[i]] != freq[runes[j]] {
        return freq[runes[i]] > freq[runes[j]]  // 频率高的在前
    }
    return runes[i] < runes[j]  // 频率相同按字典序（或任意序）
})
```

### 第三步：拼接

```go
var result strings.Builder
for _, r := range runes {
    result.WriteRune(r)
}
return result.String()
```

或者如果你想手动按频率拼接（而不是 sort 原始 rune 切片）：

```go
// 把 map 转成 []struct{rune, count} 排序
type pair struct {
    r     rune
    count int
}
pairs := make([]pair, 0, len(freq))
for r, c := range freq {
    pairs = append(pairs, pair{r, c})
}
sort.Slice(pairs, func(i, j int) bool {
    return pairs[i].count > pairs[j].count
})
// 然后每个 pair.r 重复 count 次拼接
```

---

## 进阶解法：桶排序 O(n)

上面 sort 的解法是 O(n log n)。其实可以 O(n)：

```
1. 统计频率 map[rune]int
2. 创建桶：[][]rune，桶下标 = 频率，桶里放出现这个频率的所有 rune
   例如：freq{e:3, t:1, r:1, o:2} →
   buckets[1]=[t,r], buckets[2]=[o], buckets[3]=[e]
3. 从后往前遍历桶（频率从高到低），拼接结果
```

桶排序 O(n) 但空间略大，面试能讲出来加分。

---

## 复杂度分析

| 维度 | sort 解法 | 桶排序解法 |
|------|----------|-----------|
| 时间复杂度 | O(n log n) | O(n) |
| 空间复杂度 | O(n) | O(n) |

---

## 本题对应的 Go 知识点

| 知识点 | 为什么重要 | 关联复习章节 |
|--------|-----------|-------------|
| `for _, r := range s` | 用 rune 遍历才能正确统计 Unicode 字符 | **第 01 章 · 字符串、byte 与 rune** |
| `[]int` vs `map[rune]int` | 数组快但不支持 Unicode；map 通用但略慢 | **第 03 章 · map 的底层原理** |
| `sort.Slice` + 自定义比较器 | 按非字典序排序的标准写法 | 排序专题 |
| `strings.Builder` | 避免 `+=` 字符串拼接的多次分配 | 性能优化 |

## 常见坑

| 坑 | 后果 | 正确做法 |
|----|------|---------|
| 用 `s[i]` 遍历统计频率 | 中文/emoji 被拆成多个 byte，统计错乱 | `for _, r := range s` |
| 用 `make([]int, 128)` 存频率 | Unicode rune（>127）会越界或算错 | `map[rune]int` |
| 排序时对原始字符串 `s` 直接 sort | `sort.Slice` 只能排 slice，不能排 string | 先转 `[]rune(s)` |
| 频率相同就直接按字典序排 | 题目说"任意顺序"，字典序也行，但如果 LeetCode 测试严格要注意 | 比较器里频率相同部分可以随便处理 |
| 用 `result += string(r)` 循环拼接 | 每次分配新字符串，O(n²) 总分配 | `strings.Builder` 或 `strings.Repeat` |

## 关联 LeetCode 题目

| 题号 | 题目 | 关系 |
|------|------|------|
| **347** | 前K个高频元素 | 数字版，Top K 用堆/快速选择 |
| **692** | 前K个高频单词 | 单词版，频率+字典序排序 |
| **125** | 验证回文串 | 同样涉及 rune + Unicode |
