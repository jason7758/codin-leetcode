# 257. Binary Tree Paths（二叉树的所有路径）· 变体：只保留最长路径

> LeetCode 链接：https://leetcode.cn/problems/binary-tree-paths/
>
> 本题难度：简单（本变体为中等）
>
> 涉及知识点：二叉树遍历、DFS、子树高度、路径回溯
>
> 说明：LeetCode 257 要求返回**所有**根到叶子路径；本题在其基础上**只保留最长的几条**，并且按节点值数组输出，而不是 `"1->2->5"` 字符串。

## 题目描述

给一个二叉树，找到所有最长路径。

输入：

```
    1
   / \
  2   3
 / \     \
4 5    6
   /     /
  7    8
```

输出：

```
[1,2,5,7]
[1,3,6,8]
```

补充约定：

- 路径指**根节点到叶子节点**的路径，长度按节点数计算；
- 叶子节点指没有左右孩子的节点；
- 多条最长路径长度相同时**全部返回**，顺序按先序遍历（左子树在前）；
- 空树返回空结果，节点值可以是负数。

## 示例解析

最长路径长度为 4，一共有两条：

```
1 → 2 → 5 → 7
1 → 3 → 6 → 8
```

其它路径如 `1 → 2 → 4`（长度 3）、`1 → 3 → 6`（长度 3）都不是最长，因此不返回。

---

## 解题思路

### 关键：先知道「往哪边走才最长」

只看当前节点无法判断哪条子路径更长，所以需要先算出每个节点子树的高度，再顺着高度最大的方向往下走。

### 两次 DFS

**第一遍：后序遍历求高度**

```
height(nil) = 0
height(node) = 1 + max(height(node.Left), height(node.Right))
```

对示例：

```
节点:  1  2  3  4  5  6  7  8
高度:  4  3  2  1  2  2  1  1
      ↑
   根高度 4，就是最长路径的节点数
```

**第二遍：从根往下收集路径**

- 当前节点是叶子 → 把路径加入结果；
- 否则比较左右孩子高度，只走向高度等于较大值的孩子；
- 左右孩子高度相同 → 两边都走（这就是「多条最长路径」的来源）。

### 图解（示例）

```
        1 (h=4)
       /          \
    2 (h=3)      3 (h=3)      ← 左右等高，两边都走
   /      \          \
4(h=1)  5 (h=2)     6 (h=2)   ← 只走更高的 5
          /            /
       7 (h=1)      8 (h=1)   ← 到达叶子，记录路径
```

### 复杂度

| 维度 | 复杂度 |
|------|--------|
| 时间 | **O(n)**，求高度一趟，收集路径一趟 |
| 空间 | **O(h)**，递归栈深度（h 为树高）；结果本身占 O(k·h) |

也可以一次 DFS 同时返回「高度 + 以该节点开头的最长路径」，但两次 DFS 思路更直观、更容易讲清楚。

### 代码骨架

```go
func AllLongestPaths(root *TreeNode) [][]int {
	if root == nil {
		return [][]int{}
	}

	height := make(map[*TreeNode]int)
	var calcHeight func(*TreeNode) int
	calcHeight = func(node *TreeNode) int {
		if node == nil {
			return 0
		}
		h := 1 + max(calcHeight(node.Left), calcHeight(node.Right))
		height[node] = h
		return h
	}
	calcHeight(root)

	res := [][]int{}
	path := []int{}
	var dfs func(*TreeNode)
	dfs = func(node *TreeNode) {
		path = append(path, node.Val)
		if node.Left == nil && node.Right == nil {
			res = append(res, append([]int(nil), path...)) // 拷贝一份
		} else {
			lh, rh := height[node.Left], height[node.Right]
			if lh >= rh {
				dfs(node.Left)
			}
			if rh >= lh {
				dfs(node.Right)
			}
		}
		path = path[:len(path)-1] // 回溯
	}
	dfs(root)
	return res
}
```

> 本仓库的 `solution.go` 只保留函数骨架，具体实现留给自己写。

---

## 常见坑

### 坑 1：回溯时忘记把当前节点弹出

`path` 是复用的切片，进入节点 `append`，离开时必须 `path = path[:len(path)-1]`，否则兄弟分支会带着别人的路径。

### 坑 2：结果里存了 path 的引用而不是拷贝

```go
res = append(res, path)                        // ❌ 后续回溯会改掉已存的结果
res = append(res, append([]int(nil), path...)) // ✅
```

### 坑 3：把「没有左孩子」当成叶子

叶子必须是 `Left == nil && Right == nil`。只有单侧孩子的节点还要继续往下走，例如示例里的 5 和 6。

### 坑 4：只走左孩子或只走一边

左右子树等高时两条路径都是答案，`if lh >= rh` 和 `if rh >= lh` 要各写一次，不能写成 `else if`。

### 坑 5：空树返回 `nil` 还是空切片

返回 `nil` 语义上也是空，但测试用 `reflect.DeepEqual` 对比时 `nil` 与 `[][]int{}` 不相等。统一返回 `[][]int{}`，避免歧义。

---

## 本题对应的 Go 知识点

| 知识点 | 说明 |
|--------|------|
| 递归 DFS | 后序求高度、前序收集路径 |
| 切片回溯 | `append` 进入、切片截断退出 |
| 切片拷贝 | `append([]int(nil), path...)` 复制路径快照 |
| map 记忆 | 用 `map[*TreeNode]int` 缓存高度，避免重复计算 |
| nil 判断 | 空树、单侧孩子、叶子三种情况要分开处理 |

---

## 关联题目

| 题号 | 题目 | 关系 |
|------|------|------|
| **104** | 二叉树的最大深度 | 本题第一遍 DFS 的基础 |
| **257** | 二叉树的所有路径 | 本题的基础版：收集所有根到叶子路径，不筛最长 |
| **543** | 二叉树的直径 | 最长路径不一定经过根，边数口径 |
| **124** | 二叉树中的最大路径和 | 路径可以拐弯，答案不是路径而是和 |
| **988** | 从叶结点开始的最小字符串 | 根到叶路径的另一种筛选 |
| **1026** | 节点与其祖先之间的最大差值 | 自顶向下带状态的 DFS |

**树形 DFS 的核心：先想清楚「每个节点需要向上返回什么」，再决定遍历顺序。**

---

## 自测

```bash
go test -v ./problems/0257-binary-tree-paths/
```

测试覆盖：题目示例、空树、单节点、左右等高、单链、单侧子树更深、同子树多条最长路径、负数节点。
