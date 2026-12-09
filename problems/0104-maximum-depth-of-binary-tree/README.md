# 104. Maximum Depth of Binary Tree（二叉树的最大深度）

> LeetCode 链接：https://leetcode.cn/problems/maximum-depth-of-binary-tree/
>
> 本题难度：简单
>
> 涉及知识点：二叉树、DFS（后序遍历）、BFS（层序遍历）、递归

## 题目描述

给定一个二叉树 `root`，返回其最大深度。

二叉树的**最大深度**是指从根节点到最远叶子节点的最长路径上的**节点数**。

## 示例

### 示例 1

```
输入: root = [3,9,20,null,null,15,7]
输出: 3
```

```
        3          ← 第 1 层
       / \
      9  20        ← 第 2 层
        /  \
       15   7      ← 第 3 层
```

### 示例 2

```
输入: root = [1,null,2]
输出: 2
```

### 示例 3

```
输入: root = []
输出: 0
```

## 提示

- 树中节点的数量在 `[0, 10^4]` 区间内
- `-100 <= Node.val <= 100`

---

## 思路一：DFS 后序遍历（推荐）

一棵树的最大深度 = `1 + max(左子树深度, 右子树深度)`，空树深度为 0。

这是一个天然的后序遍历：先拿到左右子树的结果，再合并给父节点。

```go
func MaxDepth(root *TreeNode) int {
	if root == nil {
		return 0
	}
	return 1 + max(MaxDepth(root.Left), MaxDepth(root.Right))
}
```

### 递归展开（示例 1）

```
MaxDepth(3)
= 1 + max(MaxDepth(9), MaxDepth(20))
= 1 + max(1, 1 + max(MaxDepth(15), MaxDepth(7)))
= 1 + max(1, 1 + max(1, 1))
= 1 + max(1, 2)
= 3
```

叶子节点（9、15、7）的左右孩子都是 `nil`，返回 `0`，因此叶子自身返回 `1`。

---

## 思路二：BFS 层序遍历

每处理完一整层，深度加 1；队列为空时层数就是最大深度。

```go
func MaxDepthBFS(root *TreeNode) int {
	if root == nil {
		return 0
	}

	queue := []*TreeNode{root}
	depth := 0

	for len(queue) > 0 {
		depth++
		size := len(queue) // 当前层的节点数，必须先记下来
		for i := 0; i < size; i++ {
			node := queue[0]
			queue = queue[1:]
			if node.Left != nil {
				queue = append(queue, node.Left)
			}
			if node.Right != nil {
				queue = append(queue, node.Right)
			}
		}
	}
	return depth
}
```

### 两种解法对比

| 解法 | 时间 | 空间 | 特点 |
|------|------|------|------|
| DFS 递归 | O(n) | O(h)，最坏 O(n) | 代码最短，面试首选 |
| BFS 层序 | O(n) | O(w)，w 为最大层宽 | 天然按层处理，可扩展求最小深度/层序结果 |

其中 `h` 是树高，`w` 是树的最大宽度；平衡树 `h = O(log n)`，链状树 `h = O(n)`。

---

## 本题对应的 Go 知识点

| 知识点 | 说明 |
|--------|------|
| `root == nil` | Go 中空指针判断，递归的终止条件 |
| `max(a, b)` | Go 1.21+ 内置函数，无需自己写 |
| 递归 | 函数内调用自身，靠调用栈保存现场 |
| `[]*TreeNode` 当队列 | `queue = queue[1:]` 出队，`append` 入队 |
| 先记录 `size` | BFS 按层处理的关键，循环中队列长度会变化 |

---

## 常见坑

### 坑 1：空树返回 1

```go
if root == nil {
	return 1   // ❌ 空树深度应为 0
}
```

### 坑 2：把深度当成「边数」

题目定义的是**节点数**：只有根节点的树深度为 1，不是 0。如果按边数算，最后要 `+1`，容易和「高度」混淆。

### 坑 3：只递归一侧

```go
return 1 + MaxDepth(root.Left)   // ❌ 漏掉右子树
```

必须对左右都递归并取 `max`。

### 坑 4：BFS 中边遍历边用 `len(queue)` 控制内层循环

```go
for i := 0; i < len(queue); i++ {   // ❌ len(queue) 会随入队变化
```

必须先把当前层长度存进 `size`，否则会把下一层的节点也当成当前层。

### 坑 5：担心 10^4 节点链导致递归栈溢出

Go 的 goroutine 栈是动态增长的，深度 10^4 的递归完全没问题。若面试官强调不能递归，可改用 BFS 或显式栈。

---

## 关联题目

| 题号 | 题目 | 关系 |
|------|------|------|
| **111** | 二叉树的最小深度 | 同样递归，但叶子判定和「取 min」更易错 |
| **110** | 平衡二叉树 | 复用「求子树高度」的逻辑 |
| **543** | 二叉树的直径 | 后序遍历中合并左右深度 |
| **559** | N 叉树的最大深度 | 把左右孩子换成孩子数组 |
| **102** | 二叉树的层序遍历 | BFS 模板，本题的按层计数版 |
| **226** | 翻转二叉树 | 递归处理左右子树的基础题 |

**二叉树递归通用套路：先想清楚「空节点返回什么」和「当前节点如何合并左右子树的结果」。**

---

## 自测

```bash
go test -v ./problems/0104-maximum-depth-of-binary-tree/
```

测试覆盖：官方三个示例、单节点、纯左链、纯右链、完全平衡树、左子树更深、10000 节点链。
