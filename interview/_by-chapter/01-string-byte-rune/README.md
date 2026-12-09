# 第 01 章 · 字符串、byte 与 rune

> 对应复习册章节：**第一篇 · 语言基石 · 01 字符串、byte 与 rune**

## 核心知识

| 知识点 | 结论 |
|--------|------|
| `len(s)` 是什么 | **字节数**，不是字符数 |
| `s[i]` 是什么 | 第 i 个 **byte**，不是 rune |
| `len([]rune(s))` | 字符数（rune 数） |
| `[]rune(s)[i]` | 第 i 个 **字符** |
| `for i, r := range s` | i 是 **byte 偏移**，r 是 rune |
| `s[a:b]` 切片 | 必须用 **byte 偏移**，切到半个字符就是乱码 |
| `strings.Index` | 返回 **byte 偏移**，不是字符下标 |

## 推荐阅读顺序

1. **易错点代码**（先看，建立直觉）
   - [`mistakes/code/string-byte-vs-rune/`](../../mistakes/code/string-byte-vs-rune/) — `s[i]` vs `[]rune` vs `for range s` 三者区别 + 性能 benchmark
2. **面试手写题**（练，把知识变成代码能力）
   - [`interview/string-rune-safe/`](../../string-rune-safe/) — UTF-8 安全字符串操作五连问（字符数 / 截断 / 反转 / 子串 / 脏数据检测）
3. **LeetCode 实战**（再做，检验是否真会了）— 见下方 LeetCode 小节
4. **Go 标准库速查**
   - `unicode.IsLetter / unicode.IsNumber / unicode.ToLower`
   - `unicode/utf8.DecodeRuneInString / RuneCountInString`

---

## 面试手写题

### [UTF-8 安全的字符串操作](../../string-rune-safe/)

| 项目 | 内容 |
|------|------|
| 代码 | [`interview/string-rune-safe/main.go`](../../string-rune-safe/main.go) |
| 说明 | [`interview/string-rune-safe/README.md`](../../string-rune-safe/README.md) |
| 核心考点 | `len` vs `RuneCountInString`、`for range s` 的 `i` 是字符边界、按字符截断/反转/取子串、rune ≠ 字素簇 |

**五个小问，每题戳一个知识点：**

| 小问 | 函数 | 关键点 |
|------|------|--------|
| 1 | `RuneLen` | 字符数用 `utf8.RuneCountInString`，零分配 |
| 2 | `Truncate` | **`for i := range s` 的 i 永远落在字符边界 → `s[:i]` 安全** |
| 3 | `Reverse` | 必须转 `[]rune`，字节反转会把中文拆碎 |
| 4 | `SubStr` | `s[1:3]` 是字节偏移，会切出乱码 |
| 5 | `CountInvalid` | 脏数据检测，判断条件是 `r == RuneError && size == 1` |

**本章最值得记的一个技巧（第 2 问）：**

```go
// 想截前 n 个字符，不需要 []rune(s)
count := 0
for i := range s {           // 只要 i，不要 r
    if count == n {
        return s[:i] + "…"   // i 是第 n+1 个字符的起点 → 天然安全
    }
    count++
}
```

**进阶加分点：** rune 数 ≠ 人眼字符数。`"🇨🇳"` 是 2 个 rune、`"👨‍👩‍👧"` 是 5 个 rune，但人眼都只看成 1 个字符（**字素簇 grapheme cluster**）。标准库处理不了，需要 `rivo/uniseg`。

---

## LeetCode 实战

### [125. Valid Palindrome（验证回文串）](../../../problems/0125-valid-palindrome/)

| 项目 | 内容 |
|------|------|
| LeetCode 原题 | https://leetcode.cn/problems/valid-palindrome/ |
| 本地题目说明 | [`problems/0125-valid-palindrome/README.md`](../../../problems/0125-valid-palindrome/README.md) |
| 核心考点 | 双指针 + rune 切片 + `unicode.IsLetter/IsNumber` + `unicode.ToLower` |
| 代码位置 | `problems/0125-valid-palindrome/solution.go`（待实现） |
| 测试位置 | `problems/0125-valid-palindrome/solution_test.go`（待实现） |

**这道题是本章知识点的综合演练：**

| 你如果这样写 | 踩了哪条规则 | 后果 |
|-------------|-------------|------|
| 直接 `s[i]` 做双指针 | 违反 `s[i]` 是 byte 不是 rune | 中文被拆碎，判断错误 |
| 用 `s[i] >= 'a' && s[i] <= 'z'` | 违反 Unicode 字母不能用 ASCII 范围判断 | 漏判非 ASCII 字母（À、é、你等） |
| `for i := 0; i < len(s); i++` 跳过非字母 | `i` 是 byte 下标，跳过一个字母可能跳 3 个字节 | 越界 panic 或切到半个字符 |
| 用 `strings.Index` 定位 | 返回的是 byte 偏移 | 后续切片 / 判断全都错 |

**正确思路：**
1. 先 `runes := []rune(s)` 转 rune 切片（一次分配，后面随机访问安全）
2. 双指针 `left, right := 0, len(runes)-1` 在 rune 切片上移动
3. 跳过非字母数字用 `!unicode.IsLetter(r) && !unicode.IsNumber(r)`
4. 比较时用 `unicode.ToLower(runes[left]) != unicode.ToLower(runes[right])`

**进阶挑战：** 不转 rune 切片，用 `utf8.DecodeRuneInString` + `utf8.DecodeLastRuneInString` 直接在 byte 切片上做双指针，空间 O(1)。能写出来说明这章真的吃透了。

### [451. Sort Characters By Frequency（根据字符出现频率排序）](../../../problems/0451-sort-characters-by-frequency/)

| 项目 | 内容 |
|------|------|
| LeetCode 原题 | https://leetcode.cn/problems/sort-characters-by-frequency/ |
| 本地题目说明 | [`problems/0451-sort-characters-by-frequency/README.md`](../../../problems/0451-sort-characters-by-frequency/README.md) |
| 核心考点 | `for _, r := range s` 遍历统计频率、`[]int` vs `map[rune]int` 选择、`sort.Slice` 自定义比较器 |
| 与第 03 章的交叉 | 频率统计本质是 map 的使用（key=rune, value=count），见 [第 03 章 map 索引](../03-map/README.md) |

**这道题是第 01 章 + 第 03 章的交叉演练：**

| 步骤 | 涉及章节 | 关键写法 |
|------|---------|---------|
| 统计频率时怎么遍历字符串 | **01 章** | `for _, r := range s`（不是 `s[i]`） |
| 用数组还是 map | **03 章** | ASCII 限定用 `[]int`（快），支持 Unicode 必须 `map[rune]int` |
| 排序时用 rune 切片 | **01 章** | `[]rune(s)` 再 `sort.Slice`（string 不能直接 sort） |

**常见坑速查：**

| 坑 | 错误代码 | 后果 |
|----|---------|------|
| 用 byte 遍历 | `for i := 0; i < len(s); i++ { count[s[i]]++ }` | 中文/emoji 被拆碎，多字节 rune 算错频率 |
| 数组只开 128 | `count := make([]int, 128)` | rune > 127 时越界/错位 |
| 直接 sort string | `sort.Slice(s, ...)` | **编译错误**，string 不能按索引赋值 |
| 用 `+=` 循环拼接 | `result += string(r)` | O(n²) 分配，性能差 |

### [387. First Unique Character（字符串中的第一个唯一字符）](../../../problems/0387-first-unique-character/)

| 项目 | 内容 |
|------|------|
| LeetCode 原题 | https://leetcode.cn/problems/first-unique-character-in-a-string/ |
| 本地题目说明 | [`problems/0387-first-unique-character/README.md`](../../../problems/0387-first-unique-character/README.md) |
| 核心考点 | `for range s` 中 i 是 **byte 偏移**、ASCII 限定 vs Unicode 扩展版、**遍历顺序**决定结果 |
| 与第 03 章的交叉 | 频率统计用 `map[rune]int` 或 `[26]int`，见 [第 03 章 map 索引](../03-map/README.md) |

**这道题是 451 题的简化变种——不需要排序，但对第 01 章知识点要求更精确：**

| 步骤 | 涉及第 01 章的哪个点 | 为什么重要 |
|------|---------------------|-----------|
| 第一次遍历统计频率 | `for _, r := range s` | ASCII 限定版可以 `s[i]`，Unicode 必须 rune 遍历 |
| 第二次遍历找唯一字符 | `for i, r := range s` 中 **i 是 byte 偏移** | 返回值要求是**原始 byte 下标**，正好就是 range 的 i |
| 绝对不能用 map 遍历找 | `for c, v := range count` | map 遍历**无序**！拿到的不是字符串中的出现顺序 |

**387 vs 451 vs 003 异同（第 01 + 03 章联合考点）：**

| 维度 | 387 第一个唯一 | 451 频率排序 | **003 无重复最长子串** |
|------|---------------|-------------|---------------------|
| 核心动作 | 频率统计 + 顺序查找 | 频率统计 + 排序 | **滑动窗口 + 记录最近位置** |
| 是否需要 sort | ❌ | ✅ | ❌ |
| 哈希表存什么 | count（出现次数） | count（出现次数） | **lastIndex（最近出现位置）** |
| 遍历次数 | 2 次 | 1 次遍历 + sort | **1 次遍历**（窗口右扩 + 左收缩） |
| 窗口概念 | ❌ | ❌ | ✅ **left / right 双指针** |
| 返回值 | byte 下标 | 重排后的 string | 窗口长度 |
| ASCII/Unicode 陷阱 | s[i] vs rune | s[i] vs rune | **窗口长度用 byte 还是 rune 算** |

**003 题对第 01 章的特殊要求：**

```
ASCII 限定版：left/right 用 byte 下标，窗口长度 = right-left+1
Unicode 版：  必须用 rune 下标，窗口长度应该 = runeRight - runeLeft + 1
             或者用 for range 同时记录 byte 偏移来算
```

### [344. Reverse String（反转字符串）](../../../problems/0344-reverse-string/)

| 项目 | 内容 |
|------|------|
| LeetCode 原题 | https://leetcode.cn/problems/reverse-string/ |
| 本地题目说明 | [`problems/0344-reverse-string/README.md`](../../../problems/0344-reverse-string/README.md) |
| 核心考点 | **string 不可变必须转切片**、ASCII 用 `[]byte` / Unicode 必须 `[]rune`、`len(s)` 对 Unicode 不准 |
| 关联 LeetCode 387 | 同是"byte vs rune"选择，但 387 是**只读统计**，344 是**修改写入** |

**344 题把"byte vs rune"的坑踩在你脸上——因为它要修改数据：**

```go
// ❌ 错法：按 byte 反转 Unicode
bs := []byte("你好")
reverse(bs)         // 中文被拆成乱码！

// ✅ 正确：转 rune 再反转
runes := []rune("你好")
reverse(runes)      // ['好', '你']
string(runes)       // "好你"
```

**四题（125/387/451/003）和 344 的区别：**

| 题目 | 读还是写 | 踩坑方式 |
|------|---------|---------|
| 125 验证回文串 | 读 | 用 `s[i]` 比字符 |
| 387 第一个唯一 | 读 | 用 `s[i]` 统计频率 |
| 451 频率排序 | 读 | 用 `s[i]` 统计 |
| 003 最长子串 | 读 | 窗口长度用 byte 数 |
| **344 反转字符串** | **写** | **直接改 string / 按 byte 反转 Unicode** |

**口诀：读数据用 range 自动解码，改数据先转 rune 切片。**

## 常见坑

| 写法 | 错在哪 | 正确做法 |
|------|--------|---------|
| `for i := 0; i < len(s); i++ { use s[i] }` | 中文/emoji 被拆成 byte | `for i, r := range s` |
| `s[i] >= 'a' && s[i] <= 'z'` | 只能判 ASCII，Unicode 字母漏掉 | `unicode.IsLetter(r)` |
| `s[a:b]` 用字符下标 | 切到半个字符 → 乱码 | `s[a:b]` 用 **byte 偏移**，或先转 `[]rune` |
| 循环里反复 `[]rune(s)` | 每次 O(n) + 堆分配 | 能用 `for range s` 就别转；一次转好存起来 |
