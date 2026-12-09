# 144. Binary Tree Preorder Traversal（二叉树的前序遍历）

> LeetCode 链接：https://leetcode.cn/problems/binary-tree-preorder-traversal/
>
> 本题难度：简单
>
> 涉及知识点：二叉树、DFS、递归、显式栈、Morris 遍历

## 题目描述

给你二叉树的根节点 `root`，返回它节点值的**前序遍历**。

前序遍历顺序：**根节点 → 左子树 → 右子树**。

## 示例

### 示例 1

```
输入: root = [1,null,2,3]
输出: [1,2,3]
```

```
    1
     \
      2
     /
    3
```

### 示例 2

```
输入: root = []
输出: []
```

### 示例 3

```
输入: root = [1]
输出: [1]
```

## 提示

- 树中节点数目在 `[0, 100]` 范围内
- `-100 <= Node.val <= 100`
- **进阶**：递归算法很简单，你可以通过迭代算法完成吗？

---

## 思路一：递归（最直观）

“根 → 左 → 右”直接翻译成代码：进入节点先记录自己，再递归左右。

```go
func PreorderTraversal(root *TreeNode) []int {
	res := []int{}

	var dfs func(*TreeNode)
	dfs = func(node *TreeNode) {
		if node == nil {
			return
		}
		res = append(res, node.Val) // 根
		dfs(node.Left)              // 左
		dfs(node.Right)             // 右
	}
	dfs(root)

	return res
}
```

递归调用栈深度等于树高 `h`，链状树最坏为 O(n)。

---

## 思路二：迭代 + 显式栈（面试常考）

用切片模拟栈。关键细节：**先压右孩子，再压左孩子**，这样左孩子会先出栈，顺序才是“根 → 左 → 右”。

```go
func PreorderTraversalIterative(root *TreeNode) []int {
	res := []int{}
	if root == nil {
		return res
	}

	stack := []*TreeNode{root}
	for len(stack) > 0 {
		node := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		res = append(res, node.Val)

		if node.Right != nil {
			stack = append(stack, node.Right) // 先压右
		}
		if node.Left != nil {
			stack = append(stack, node.Left) // 后压左，左先出
		}
	}

	return res
}
```

### 执行过程（root = [1,null,2,3]）

| 步骤 | 出栈 | 访问 | 入栈（先右后左） | 结果 |
|------|------|------|------------------|------|
| 1 | 1 | 1 | 2 | [1] |
| 2 | 2 | 2 | 3 | [1,2] |
| 3 | 3 | 3 | — | [1,2,3] |

---

## 思路三：Morris 遍历（进阶，O(1) 空间）

利用叶子节点的空右指针建立“线索”，遍历完再拆掉，不需要栈也不需要递归。

```go
func MorrisPreorder(root *TreeNode) []int {
	res := []int{}
	cur := root

	for cur != nil {
		if cur.Left == nil {
			res = append(res, cur.Val)
			cur = cur.Right
			continue
		}

		// 找左子树的最右节点（中序前驱）
		prev := cur.Left
		for prev.Right != nil && prev.Right != cur {
			prev = prev.Right
		}

		if prev.Right == nil {
			res = append(res, cur.Val) // 第一次到达，访问根
			prev.Right = cur           // 建线索
			cur = cur.Left
		} else {
			prev.Right = nil // 第二次到达，拆线索
			cur = cur.Right
		}
	}

	return res
}
```

面试里先写递归/栈版本即可，Morris 作为加分项。

### 三种解法对比

| 解法 | 时间 | 空间 | 特点 |
|------|------|------|------|
| 递归 | O(n) | O(h) | 代码最短 |
| 显式栈 | O(n) | O(h) | 面试常考，需注意入栈顺序 |
| Morris | O(n) | O(1) | 进阶加分，会临时修改树结构 |

---

## 本题对应的 Go 知识点

| 知识点 | 说明 |
|--------|------|
| `var dfs func(*TreeNode)` | 闭包递归必须先声明变量，再赋值函数体 |
| `[]*TreeNode` 当栈 | `append` 入栈，`stack[:len(stack)-1]` 出栈 |
| `root == nil` | 空树直接返回空切片 |
| `[]int{}` vs `nil` | 返回空切片而非 nil，测试里 `reflect.DeepEqual` 才好比较 |
| 切片共享底层数组 | 递归中 `res` 是闭包捕获的变量，直接 `append` 即可 |

---

## 常见坑

### 坑 1：迭代时先压左、再压右

```go
stack = append(stack, node.Left)  // ❌ 左后出栈，顺序变成 根→右→左
stack = append(stack, node.Right)
```

栈是后进先出，要得到“左先访问”，必须**后压左**。

### 坑 2：空树没判断

迭代版直接 `stack := []*TreeNode{root}`，如果 `root == nil`，循环里会对 nil 取 `.Right` 导致 panic。先判空，或者循环里判 `node != nil`。

### 坑 3：闭包递归忘记先声明

```go
dfs := func(node *TreeNode) {   // ❌ 不能在函数体里引用未定义的 dfs
	dfs(node.Left)
}
```

要写成：

```go
var dfs func(*TreeNode)
dfs = func(node *TreeNode) { ... }
```

### 坑 4：把前序写成后序

前序是“访问根”放在最前面；如果放到最后就变成后序遍历（145 题）。

### 坑 5：递归深度担心 10^4

本题节点数只有 100，递归完全安全。但如果是 10^4 节点的链，Go 的栈可动态增长也能扛住；面试官追问时可以用迭代版。

---

## 关联题目

| 题号 | 题目 | 关系 |
|------|------|------|
| **94** | 二叉树的中序遍历 | 同一模板，调整访问位置 |
| **145** | 二叉树的后序遍历 | 迭代版最麻烦，可“根右左”后反转 |
| **102** | 二叉树的层序遍历 | BFS，按层输出 |
| **589** | N 叉树的前序遍历 | 孩子从两个变成数组 |
| **257** | 二叉树的所有路径 | 前序遍历 + 路径回溯 |
| **104** | 二叉树的最大深度 | 前序/后序都能求深度 |

**前中后序的递归只差“访问根”这一行的位置；迭代版则决定用栈的压入顺序来模拟。**

---

## 自测

```bash
go test -v ./problems/0144-binary-tree-preorder-traversal/
```

测试覆盖：官方三个示例、完全二叉树、纯左链、纯右链、负数值、不平衡树、10000 节点右链；递归版和迭代版各跑一遍相同用例。
