# Go 面试题：UTF-8 安全的字符串操作

> 对应复习册：第 01 章（字符串、byte 与 rune）
>
> 代码：[main.go](main.go) · 运行：`go run ./interview/string-rune-safe/`

---

## 一、题目描述

面试官给一段包含中文、emoji 的字符串，要求实现 5 个工具函数。**每一问都埋着一个 string / rune 的坑**：

| 小问 | 函数 | 考察点 |
|------|------|--------|
| 1 | `RuneLen(s string) int` | 字符数 ≠ 字节数 |
| 2 | `Truncate(s string, n int) string` | 按字符截断，**不能切坏多字节字符** |
| 3 | `Reverse(s string) string` | 按字符反转，不是按字节 |
| 4 | `SubStr(s string, start, end int) string` | 按字符下标取子串，不是字节偏移 |
| 5 | `CountInvalid(s string) int` | 识别非法 UTF-8 字节（脏数据检测） |

**要求：除了第 3、4 问必须建 rune 切片外，其余尽量零分配。**

---

## 二、先记住这张表（整道题的地基）

以 `s := "你好go"` 为例（**8 字节，4 个字符**）：

```
字节下标:  0    1    2    3    4    5    6    7
         ┌──── 你 ────┐┌──── 好 ────┐┌ g ┐┌ o ┐
         e4   bd   a0   e5   a5   bd   67   6f

rune 下标:      0              1         2    3
```

| 表达式 | 返回什么 | 结果 |
|--------|---------|------|
| `len(s)` | **字节数** | `8` |
| `utf8.RuneCountInString(s)` | **字符数** | `4` |
| `s[i]` | 第 i 个**字节**（`byte` 类型） | `s[1]` = `0xbd`（半个"你"） |
| `[]rune(s)[i]` | 第 i 个**字符**（`rune` 类型） | `[]rune(s)[1]` = `'好'` |
| `for i, r := range s` | `i` = **字节偏移**，`r` = rune | `i` 依次是 `0,3,6,7` |
| `s[a:b]` | 按**字节偏移**切片 | `s[3:6]` = `"好"`，`s[1:3]` = 乱码 |
| `strings.Index(s, "go")` | **字节偏移** | `6`（不是字符下标 2） |

**一句话：Go 里所有「下标」默认都是字节偏移，只有 `[]rune` 之后才是字符下标。**

---

## 三、逐问讲解

### 1. `RuneLen` —— 字符数

```go
func RuneLen(s string) int {
    return utf8.RuneCountInString(s)
}
```

为什么不用 `len([]rune(s))`？两者结果一样，但 `utf8.RuneCountInString` **不分配内存**，只扫一遍字节；`[]rune(s)` 要新建一个 rune 切片。高频调用时差别明显。

---

### 2. `Truncate` —— 按字符截断（本题最有价值的一问）

**需求：** 截到最多 n 个字符，超出加 `…`。业务场景就是列表页的标题截断、日志截断。

**错误写法（新手必踩）：**

```go
// ❌ 按字节切
func Truncate(s string, n int) string {
    if len(s) <= n { return s }
    return s[:n] + "…"     // n 是字符数，但 s[:n] 是字节切片 → 切出半个中文字
}
```

`Truncate("你好，世界！", 3)` 会得到 `"你\xe5…"`，前端渲染就是一堆 `��`。

**正确写法（零分配）：**

```go
func Truncate(s string, n int) string {
    if n <= 0 {
        return ""
    }
    count := 0
    for i := range s {        // 注意：这里只要 i，不要 r
        if count == n {
            return s[:i] + "…" // i 是第 n+1 个字符的起始字节偏移 → s[:i] 正好是前 n 个字符
        }
        count++
    }
    return s                   // 字符数没超过 n
}
```

**核心技巧：`for i := range s` 的 `i` 永远落在字符边界上**，所以 `s[:i]` 天然安全，不需要先转 `[]rune`。

**手工验证 `Truncate("你好，世界！", 3)`：**

```
i=0  count=0 ≠ 3 → count=1
i=3  count=1 ≠ 3 → count=2
i=6  count=2 ≠ 3 → count=3
i=9  count=3 == 3 → return s[:9] + "…" = "你好，…"   ✅
```

---

### 3. `Reverse` —— 按字符反转

```go
func Reverse(s string) string {
    runes := []rune(s)                        // 必须转 rune
    for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
        runes[i], runes[j] = runes[j], runes[i]
    }
    return string(runes)
}
```

**反例：按字节反转** → `"你好go"` 变成 `"og\xbd\xa5堽\xe4"`，中文全碎。

> 这里为什么不能像 `Truncate` 那样避免 `[]rune`？因为反转需要**从后往前逐个访问字符**，而 UTF-8 是变长编码，没法从末尾直接定位上一个字符的起点，必须整体解码。

---

### 4. `SubStr` —— 按字符下标取子串

```go
func SubStr(s string, start, end int) string {
    runes := []rune(s)
    if start < 0 { start = 0 }
    if end > len(runes) { end = len(runes) }
    if start >= end { return "" }
    return string(runes[start:end])
}
```

**为什么必须转 rune：** `s[1:3]` 是字节偏移 1~3，正好切在"你"（0~2）和"好"（3~5）中间 → `"\xbd\xa0"` 乱码。

**边界处理很重要：** 负 start、越界 end、start >= end 都要兜住，否则会 panic（`slice bounds out of range`）。

---

### 5. `CountInvalid` —— 脏数据检测

```go
func CountInvalid(s string) int {
    cnt := 0
    for i := 0; i < len(s); {
        r, size := utf8.DecodeRuneInString(s[i:])
        if r == utf8.RuneError && size == 1 {
            cnt++          // 非法字节
        }
        i += size
    }
    return cnt
}
```

**为什么需要它：** 从网络、文件、数据库读到的字符串可能含非法 UTF-8。直接转 `[]rune` 会把每个非法字节变成 `U+FFFD`（`�`），**默默吞掉问题**。面试时能说出"先校验再处理"是加分项。

**注意判断条件必须是 `r == RuneError && size == 1`**：因为合法的 `U+FFFD` 字符本身也是 `RuneError`，但它 `size == 3`。

---

## 四、进阶坑：rune 数 ≠ 人眼看到的字符数

这是**区分候选人水平**的地方：

| 字符串 | 字节数 | rune 数 | 人眼看到 |
|--------|--------|---------|---------|
| `"你好"` | 6 | 2 | 2 |
| `"🇨🇳"` | 8 | **2** | **1** 个国旗 |
| `"👍🏽"` | 8 | **2** | **1** 个点赞 |
| `"👨‍👩‍👧"` | 18 | **5** | **1** 个家庭 |

**原因：** emoji 可以由多个码点（rune）组合而成：

- **ZWJ 序列**：`👨` + `ZWJ` + `👩` + `ZWJ` + `👧` → 组合成一个家庭 emoji
- **Regional Indicator**：`🇨` + `🇳` → 组合成国旗
- **肤色修饰符**：`👍` + `🏽` → 组合成同一个点赞

**`RuneLen` 统计的是「码点」，不是「字素簇（grapheme cluster）」。** 需要按视觉字符处理，标准库做不到，得用第三方库（如 `github.com/rivo/uniseg`）。

面试时主动提这一点，能立刻把自己和只会背 `len([]rune(s))` 的候选人区分开。

---

## 五、性能要点

| 写法 | 分配 | 适用 |
|------|------|------|
| `for i, r := range s` | **0 次** | ✅ 只遍历，首选 |
| `utf8.RuneCountInString(s)` | **0 次** | ✅ 只数字符 |
| `[]rune(s)` | 1 次（O(n) 内存） | 需要按下标随机访问或修改 |
| 循环里反复 `[]rune(s)` | **N 次** | ❌ 性能杀手 |

实测（10 万字符中文串）：`[]rune` + range 约 **500 μs / 400 KB**，`range` 直接遍历约 **230 μs / 0 B**。

> 更多对比见 `mistakes/code/string-byte-vs-rune/` 里的 benchmark。

---

## 六、常见坑速查

| 坑 | 错误代码 | 后果 |
|----|---------|------|
| 用 `len(s)` 当字符数 | `if len(s) > 10 { ... }` | 中文串被提前截断 |
| 用 `s[i]` 判断是不是字母 | `s[i] >= 'a' && s[i] <= 'z'` | 中文、大写全漏，且只检查了首字节 |
| 按字节截断 | `s[:n]` | 切出半个字符 → 乱码 |
| 按字节反转 | `[]byte` 反转 | 中文全碎 |
| 忘了判断 `size == 1` | `if r == utf8.RuneError` | 合法的 `U+FFFD` 被误判为脏数据 |
| 循环里反复 `[]rune(s)` | `for ... { len([]rune(s)) }` | 每次都 O(n) + 堆分配 |

---

## 七、面试追问

**Q1：为什么 `for i := range s` 里的 `i` 是字节偏移而不是 0,1,2,3？**
因为 Go 底层的字符串就是 `[]byte`，range 在字节序列上滑动，每解出一个 rune 就跳过它占的字节数。`"你好go"` 的 `i` 依次是 `0, 3, 6, 7`。

**Q2：`Truncate` 为什么能避免 `[]rune` 转换？**
因为我们只需要"找到第 n 个字符的起始字节位置"，`for i := range s` 天然提供这个信息，取到 `i` 就可以直接 `s[:i]` 切片，无需整体解码。

**Q3：`SubStr` 能不能也避免 `[]rune`？**
不能（优雅地）。按字符下标取子串需要从 start 开始逐个解码到 end，用 `utf8.DecodeRuneInString` 手写循环可以避免整体转换，但代码复杂度上升，收益不大。推荐 `[]rune`。

**Q4：`strings.Index` 返回的是什么？**
**字节偏移**。`strings.Index("你好go", "go")` 返回 `6`，不是 `2`。要用它做切片必须转换成 rune 下标，否则会切出乱码。

**Q5：怎么判断一个字符串是不是纯 ASCII？**
```go
func isASCII(s string) bool {
    for i := 0; i < len(s); i++ {
        if s[i] >= utf8.RuneSelf { // 128
            return false
        }
    }
    return true
}
```
纯 ASCII 时可以放心用 `s[i]`，这也是很多库的标准优化路径（先判断 ASCII，是就快路径，否则走 rune 路径）。

---

## 八、关联内容

| 内容 | 关系 |
|------|------|
| [mistakes/code/string-byte-vs-rune](../../mistakes/code/string-byte-vs-rune/) | 可运行的错误示例 + benchmark |
| [第 01 章章节索引](../_by-chapter/01-string-byte-rune/README.md) | 本章知识点总览 |
| [125 验证回文串](../../problems/0125-valid-palindrome/) | 应用：Unicode 回文判断 |
| [387 第一个唯一字符](../../problems/0387-first-unique-character/) | 应用：unicode.IsLetter/IsDigit |
| [451 按频率排序](../../problems/0451-sort-characters-by-frequency/) | 应用：rune 统计 + 排序 |
| [3 无重复最长子串](../../problems/0003-longest-substring-without-repeating/) | 应用：窗口长度按 rune 算 |
| [344 反转字符串](../../problems/0344-reverse-string/) | 应用：本题第 3 问的 LeetCode 版 |
