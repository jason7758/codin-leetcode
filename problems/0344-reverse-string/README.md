# 344. Reverse String（反转字符串）

> LeetCode 链接：https://leetcode.cn/problems/reverse-string/
>
> 本题难度：简单
>
> 涉及知识点：字符串、双指针、Unicode/UTF-8

## 题目描述

编写一个函数，其作用是将输入的字符串反转过来。输入字符串以字符数组 `s` 的形式给出。

不要给另外的数组分配额外的空间，你必须**原地修改输入数组**、使用 O(1) 额外空间的条件下完成。

## 示例

### 示例 1

```
输入: s = ["h","e","l","l","o"]
输出: ["o","l","l","e","h"]
```

### 示例 2

```
输入: s = ["H","a","n","n","a","h"]
输出: ["h","a","n","n","a","H"]
```

### 示例 3：含 Unicode（扩展）

```
输入: s = []rune("你好世界")
输出: []rune("界世好你")
注意：原题 s 是 []byte，只包含 ASCII。扩展版支持 Unicode 时要转 []rune
```

## 提示

- `1 <= s.length <= 10^5`
- `s[i]` 都是 ASCII 码表中的可打印字符（原题限定 ASCII）
- **扩展版**：如果输入是 `string`（不是 `[]byte`）且包含 Unicode，怎么反转？

---

## 核心思路：双指针交换

### 原地反转 O(1) 空间

```
left = 0, right = len(s) - 1

循环条件: left < right
  交换 s[left] 和 s[right]
  left++
  right--
```

### 图解：s = ["h","e","l","l","o"]

```
left=0, right=4:  swap(s[0], s[4])  → ["o","e","l","l","h"]
left=1, right=3:  swap(s[1], s[3])  → ["o","l","l","e","h"]
left=2, right=2:  结束（left 不再 < right）

结果: ["o","l","l","e","h"]
```

---

## 重点：ASCII vs Unicode 的陷阱

### 原题为什么用 `[]byte` 而不是 `string`？

因为 **Go 的 string 是不可变的**！你不能直接改 `s[i]`：

```go
s := "hello"
s[0] = 'H'  // ❌ 编译错误：cannot assign to s[0]
```

要想原地修改，必须先转成可修改的切片：

```go
// ASCII 限定版
bs := []byte(s)  // string → []byte（会拷贝）
reverse(bs)
result := string(bs)
```

### Unicode 版为什么必须用 `[]rune`？

```go
s := "你好go"
bs := []byte(s)  // ['你'的3字节, '好'的3字节, 'g', 'o']  共 8 字节
reverse(bs)      // 按 byte 反转，中文被拆碎

// 结果: og乱码    ← 错误！
```

必须转 `[]rune`：

```go
runes := []rune("你好go")  // ['你', '好', 'g', 'o']  4 个 rune
reverse(runes)              // ['o', 'g', '好', '你']
result := string(runes)     // "og好你"  ← 正确！
```

---

## 两种写法对比

### 方式 1：左闭右开 `[0, n-1]`

```go
left, right := 0, len(s)-1
for left < right {
    s[left], s[right] = s[right], s[left]
    left++
    right--
}
```

### 方式 2：`i` 和 `n-1-i`

```go
n := len(s)
for i := 0; i < n/2; i++ {
    s[i], s[n-1-i] = s[n-1-i], s[i]
}
```

两种写法时间复杂度都是 O(n)，空间 O(1)，一样好。选哪个顺手。

---

## 复杂度分析

| 维度 | 复杂度 |
|------|--------|
| 时间 | O(n)（每个元素最多被交换一次） |
| 空间 | O(1)（原地修改，只用两个指针变量） |

---

## 本题对应的 Go 知识点

| 知识点 | 为什么重要 | 关联复习章节 |
|--------|-----------|-------------|
| string 不可变 | 不能原地改，必须转 `[]byte` 或 `[]rune` | **第 01 章 · 字符串、byte 与 rune** |
| `[]byte` vs `[]rune` | ASCII 用 byte 够，Unicode 必须 rune | **第 01 章** |
| `len(s)` 返回字节数 | 反转 Unicode 字符串时 `len(s)` 不准，必须转 rune 再 `len` | **第 01 章** |
| `s[i], s[j] = s[j], s[i]` | Go 不用临时变量就能交换 | Go 语法特性 |

---

## 常见坑

| 坑 | 错误代码 | 后果 |
|----|---------|------|
| 直接修改 string | `s[0] = 'H'` | ❌ 编译错误，string 不可变 |
| 按 byte 反转 Unicode | `reverse([]byte("你好"))` | 中文被拆成乱码 |
| 循环条件写成 `left <= right` | 中间元素被交换两次 | 结果正确（自己和自己交换没影响），但多做了一次无意义操作 |
| 忘了 import utf8 | 自己算 rune 位置时手动处理 UTF-8 | 容易写错，直接 `[]rune` 转最省事 |

---

## 关联 LeetCode 题目

| 题号 | 题目 | 关系 |
|------|------|------|
| **125** | 验证回文串 | 同样涉及 Unicode 处理，双指针 |
| **387** | 第一个唯一字符 | string vs rune 选择 |
| **003** | 无重复最长子串 | 双指针 + 滑动窗口 |
| **541** | 反转字符串 II | 分段反转，滑动窗口变体 |
| **151** | 反转字符串中的单词 | 先反转每个单词，再整体反转 |
| **796** | 旋转字符串 | 反转三次 |

---

## 进阶挑战

1. 手写一个 `ReverseString(s string) string`，支持 Unicode，原地修改（提示：string 不可变，必须转切片）
2. 手写一个 **O(1) 额外空间**的反转函数（不能用 `strings.Builder`、不能新建 rune 切片再拷贝回来）
3. 如果要反转**每个单词的字母顺序但保持单词位置**（"hello world" → "olleh dlrow"），怎么改？
4. 如果输入是一个**字节切片但含有 UTF-8 编码的多字节字符**，怎么保证不切坏字符？（用 `utf8.RuneCountInString` 和 `utf8.DecodeRuneInString`）
