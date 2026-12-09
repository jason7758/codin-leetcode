# 232. Implement Queue using Stacks（用栈实现队列）

> LeetCode 链接：https://leetcode.cn/problems/implement-queue-using-stacks/
>
> 本题难度：简单
>
> 涉及知识点：栈、队列、设计、均摊分析（Amortized Analysis）

## 题目描述

请你仅使用两个栈实现先入先出（FIFO）队列。队列应当支持一般队列支持的所有操作（`push`、`pop`、`peek`、`empty`）：

实现 `MyQueue` 类：

- `void push(int x)` —— 将元素 x 推到队列的末尾
- `int pop()` —— 从队列的开头移除并返回元素
- `int peek()` —— 返回队列开头的元素
- `boolean empty()` —— 如果队列为空，返回 `true`；否则，返回 `false`

**说明：**

- 你只能使用标准的栈操作（`push to top`、`peek/pop from top`、`size`、`is empty`）。
- 你所使用的语言也许不支持栈。你可以使用 list（切片）来模拟一个栈，只要是标准的栈操作即可。

**进阶：** 你能否实现每个操作**均摊**时间复杂度为 O(1) 的队列？

## 示例

### 示例 1

```
输入：
["MyQueue", "push", "push", "peek", "pop", "empty"]
[[], [1], [2], [], [], []]
输出：
[null, null, null, 1, 1, false]

解释：
MyQueue myQueue = new MyQueue();
myQueue.push(1);   // queue is: [1]
myQueue.push(2);   // queue is: [1, 2] (leftmost is front of the queue)
myQueue.peek();    // return 1
myQueue.pop();     // return 1, queue is [2]
myQueue.empty();   // return false
```

## 提示

- `1 <= x <= 9`
- 最多调用 `100` 次 `push`、`pop`、`peek` 和 `empty`
- 假设所有操作都是有效的（例如，一个空的队列不会调用 `pop` 或 `peek`）

---

## 核心思路：两个栈，一个负责入，一个负责出

栈是 LIFO（后进先出），队列是 FIFO（先进先出），顺序恰好相反。把一组数据**倒两次**就能把顺序翻回来——这正是两个栈的由来。

维护两个栈：

| 栈 | 角色 | 栈顶含义 |
|----|------|----------|
| `inStack` | 入队专用，`push` 直接压这里 | 最新的元素 |
| `outStack` | 出队 / 取队首专用，`pop` / `peek` 从这里弹 | 最旧的元素（队首） |

关键规则：**只有当 `outStack` 为空时，才把 `inStack` 整体倒进 `outStack`**。

```go
func (q *MyQueue) moveIfNeeded() {
	if len(q.outStack) > 0 {
		return // outStack 还有剩，先把它们出完
	}
	for len(q.inStack) > 0 {
		top := q.inStack[len(q.inStack)-1]
		q.inStack = q.inStack[:len(q.inStack)-1]
		q.outStack = append(q.outStack, top)
	}
}
```

为什么“只在 outStack 空时才倒”？假设 `outStack` 还有 `[1, 2]`（栈顶 1），此时 `inStack=[3]`，如果提前把 3 倒进去，`outStack` 变成 `[1, 2, 3]`，栈顶还是 1，没问题——但更关键的是反过来：**不倒才不会乱**。只要 `outStack` 非空，它的栈顶就一定是当前队首，新元素全部老实待在 `inStack` 里排队即可。

## 执行过程（push 1 → push 2 → peek → pop → empty）

| 操作 | inStack | outStack | 说明 | 返回 |
|------|---------|----------|------|------|
| push 1 | `[1]` | `[]` | 直接压入 | — |
| push 2 | `[1, 2]` | `[]` | 直接压入 | — |
| peek | `[]` | `[2, 1]` | outStack 空，倒栈：弹出 2→压入，弹出 1→压入，栈顶变 1 | 1 |
| pop | `[]` | `[2]` | outStack 非空，直接弹栈顶 1 | 1 |
| empty | `[]` | `[2]` | 两栈不都空 | false |

可以看到：**倒栈只发生了一次**，后面的 `pop` 直接受益于这次倒栈的成果。

## 为什么均摊是 O(1)

每个元素在它的生命周期里：

- 被 `push` 进 `inStack`：1 次
- 倒栈时从 `inStack` 弹出、压入 `outStack`：各 1 次（**只发生一次**）
- 被 `pop` 出 `outStack`：1 次

所以每个元素总共经历常数次栈操作，n 个元素总操作量是 O(n)，摊到每个 `push`/`pop` 上就是 **均摊 O(1)**。最坏情况下某一次 `pop` 要倒一整栈（O(n)），但这种昂贵操作不会频繁出现——这就是均摊分析的典型场景。

## 变体对比

| 实现 | push | pop / peek | 特点 |
|------|------|------------|------|
| 双栈 + 懒倒栈（本题） | O(1) | 均摊 O(1) | 推荐 |
| 双栈 + 每次都倒 | O(n) | O(1) | 简单但慢，push 时把 outStack 倒回 inStack |
| 单栈 + 递归 | — | — | 利用递归调用栈，思路巧但空间本质相同 |

---

## 本题对应的 Go 知识点

| 知识点 | 说明 |
|--------|------|
| `[]int` 当栈 | `append` 入栈，`s[:len(s)-1]` 出栈，`s[len(s)-1]` 取栈顶 |
| `len(s) == 0` 判空 | 切片判空用 `len`，不要和 `nil` 比较后做复杂判断 |
| 方法接收者 | 会修改内部切片的方法用指针接收者 `*MyQueue` |
| `moveIfNeeded` 抽方法 | 把“倒栈”抽成私有方法，`Pop` 和 `Peek` 共用，避免重复 |

---

## 常见坑

### 坑 1：每次 Pop 都把 inStack 倒进倒回

```go
// ❌ 每次都把 outStack 倒回 inStack 再倒出来，退化成 O(n)
```

正确做法是**懒倒栈**：`outStack` 空了才倒，倒完就一直用到空为止。

### 坑 2：outStack 不空时也倒栈

```go
func (q *MyQueue) moveIfNeeded() {
	for len(q.inStack) > 0 { // ❌ 没判断 outStack 是否为空
		...
	}
}
```

如果 `outStack` 还有 `[1]` 而 `inStack=[2]`，直接倒会让 `outStack` 变成 `[1, 2]`——看起来栈顶还是 1，但这只是巧合；一旦后续有更复杂的交错，顺序可能被打乱。**必须先判 `outStack` 为空才倒**。

### 坑 3：Empty 只看一个栈

```go
return len(q.outStack) == 0 // ❌ inStack 里可能还有没倒过去的元素
```

必须两个栈都为空才是空队列。

### 坑 4：Peek 不复用倒栈逻辑

`Peek` 和 `Pop` 都需要先确保 `outStack` 有元素，抽出 `moveIfNeeded` 共用，否则两边容易写出不一致的逻辑。

### 坑 5：切片出栈后容量不释放

`s = s[:len(s)-1]` 不会立刻回收底层数组，长生命周期下可能占内存。本题数据量小（最多 100 次）可以忽略；工业级实现可在合适时机重建切片。

---

## 关联题目

| 题号 | 题目 | 关系 |
|------|------|------|
| **225** | 用队列实现栈 | 本题的镜像：两个队列实现栈 |
| **20** | 有效的括号 | 栈的基础应用 |
| **739** | 每日温度 | 单调栈 |
| **155** | 最小栈 | 设计题，辅助栈维护最小值 |
| **622** | 设计循环队列 | 另一个经典设计题 |

---

## 自测

```bash
make test PROBLEM=0232-implement-queue-using-stacks
```

测试覆盖：官方示例、FIFO 顺序验证、peek 不移除、倒栈中再入队的交错顺序、空队列、push/pop 交替、负数与重复值、1000 元素大批量顺序校验。
