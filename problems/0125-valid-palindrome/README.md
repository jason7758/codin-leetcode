# 125. Valid Palindrome（验证回文串）

> LeetCode 链接：https://leetcode.cn/problems/valid-palindrome/
>
> 本题难度：简单
>
> 涉及知识点：双指针、字符串处理、Unicode/UTF-8

## 题目描述

给定一个字符串 `s` ，验证它是否是回文串，只考虑**字母和数字字符**，可以忽略字母的大小写。

**支持全 Unicode**：普通验证回文串（LeetCode 125）只考虑 ASCII 字母数字，本题在此基础上支持**任意 Unicode 字母和数字**（包括中文、日文、emoji 中的字母数字等）。

## 示例

### 示例 1

```
输入: s = "A man, a plan, a canal: Panama"
输出: true
解释: "amanaplanacanalpanama" 是回文串
```

### 示例 2

```
输入: s = "race a car"
输出: false
解释: "raceacar" 不是回文串
```

### 示例 3：含 Unicode

```
输入: s = "你好，世界！界世，好你"
输出: true
解释: 去掉非字母字符后变成 "你好世界界世好你"，是回文串
```

### 示例 4：含 emoji（emoji 是字母数字）

```
输入: s = "𝐇𝐞𝐥𝐥𝐨 🎈 oʟʟᴇʜ"
输出: true
解释: 去掉空格后变成 "𝐇𝐞𝐥𝐥𝐨oʟʟᴇʜ"，忽略大小写是回文串
```

### 示例 5：空串或全部被过滤

```
输入: s = "., "
输出: true
解释: 过滤后是空串，空串也算回文串
```

## 提示

- `1 <= s.length <= 2 * 10^5`
- `s` 由 ASCII 可打印字符和 Unicode 字符组成

## 解题思路

### 双指针（推荐）

1. 左指针从左端出发，右指针从右端出发
2. 遇到**非字母数字**就跳过
3. 遇到字母数字就判断是否相等（忽略大小写）
4. 任何一对不相等就返回 false
5. 指针相遇或交叉后返回 true

### Unicode 版的关键差异（相比普通版）

普通 LeetCode 125 只用 ASCII 判断 `s[i]` 是否在 `['a','z']` / `['A','Z']` / `['0','9']` 之间，因为 `s[i]` 取的是 byte。

但支持**全 Unicode** 时：

| 做法 | 结果 | 原因 |
|------|------|------|
| `s[i]` 当作字符用 | ❌ 乱码/漏判 | `s[i]` 是 byte，中文等多字节字符被切碎 |
| `for i, r := range s` | ❌ i 是 byte 偏移，不能当字符下标 | 双指针没法直接用 byte 偏移跳过多字节 |
| 先 `[]rune(s)` 再双指针 | ✅ 正确 | rune 切片上每个元素就是一个完整字符 |
| 用 `unicode.IsLetter` / `unicode.IsNumber` | ✅ 正确 | 标准库，能识别任意 Unicode 字母数字 |

### 双指针在 rune 切片上的写法（思路框架）

```
1. runes := []rune(s)          // 先转 rune 切片
2. left, right := 0, len(runes)-1
3. 循环 left < right:
   a. 如果 !isAlphanumeric(runes[left]) → left++
   b. 如果 !isAlphanumeric(runes[right]) → right--
   c. 如果 toLower(runes[left]) != toLower(runes[right]) → return false
   d. left++, right--
4. return true
```

### 复杂度分析

- **时间复杂度**：O(n)，每个字符最多被访问一次
- **空间复杂度**：O(n)，`[]rune(s)` 需要一次性解码 + 分配内存

### 空间更优的做法（进阶）

不转 `[]rune`，直接在 byte 切片上用 `utf8.DecodeRune` 逐字节跳过：

- 左指针每次 `utf8.DecodeRuneInString(s[left:])` 拿到完整 rune + 占了多少字节
- 右指针类似 `utf8.DecodeLastRuneInString(s[:right+1])`
- 空间降为 O(1)

但代码复杂度上去了，面试能讲清楚就行。

## Go 标准库速查

| API | 作用 |
|-----|------|
| `unicode.IsLetter(r)` | 判断是否是**任意 Unicode** 字母 |
| `unicode.IsNumber(r)` | 判断是否是**任意 Unicode** 数字 |
| `unicode.IsDigit(r)` | 判断是否是十进制数字（0-9），区别于 IsNumber |
| `unicode.ToLower(r)` | 转小写，Unicode 安全 |
| `unicode.ToUpper(r)` | 转大写 |
| `unicode/utf8.DecodeRuneInString(s[i:])` | 从 byte 切片中解码出一个 rune，返回 rune 和 size |
| `unicode/utf8.RuneCountInString(s)` | 字符串的 rune 数（字符数），等价于 `len([]rune(s))` |

## 常见误区

| 误区 | 后果 | 正确做法 |
|------|------|---------|
| `s[i]` 当作字符 | 中文被拆成多个 byte，判断失败 | `[]rune(s)[i]` 或 `for range s` |
| `s[i] >= 'a' && s[i] <= 'z'` | 只能判 ASCII，Unicode 字母（如 `À`, `你`）被漏掉 | `unicode.IsLetter(r)` |
| `strings.ToLower(s)` 后再逐 byte 处理 | 字符串被转成小写，但 byte 遍历还是错的 | `unicode.ToLower(r)` 对单个 rune 转小写 |
| `for i := 0; i < len(s); i++` 双指针 | `i` 是 byte 下标，跳过非字母时会切到半个字符 | 转 rune 切片再双指针，或用 `utf8.DecodeRune` 手动跳过 |
