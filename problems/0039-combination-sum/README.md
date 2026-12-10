# 39. Combination Sum（组合总和）

> LeetCode 链接：https://leetcode.cn/problems/combination-sum/
>
> 本题难度：中等
>
> 涉及知识点：回溯（Backtracking）、剪枝、排序

## 题目描述

给你一个**无重复**元素的整数数组 `candidates` 和一个目标整数 `target`，找出 `candidates` 中所有可以使数字和为 `target` 的组合。

`candidates` 中的同一个数字可以**无限制重复**被选取。如果至少一个数字的被选数量不同，则两种组合是不同的。

返回所有不同组合的列表，组合内部和组合之间的顺序任意。

## 示例

### 示例 1

```
输入：candidates = [2,3,6,7], target = 7
输出：[[2,2,3],[7]]
```

### 示例 2

```
输入：candidates = [2,3,5], target = 8
输出：[[2,2,2,2],[2,3,3],[3,5]]
```

### 示例 3

```
输入：candidates = [2], target = 1
输出：[]
```

## 提示

- `1 <= candidates.length <= 30`
- `2 <= candidates[i] <= 40`
- `candidates` 所有元素互不相同
- `1 <= target <= 40`

---

## 核心思路：回溯 + 剪枝

把问题看成一棵多叉决策树：每一层选一个数字，选完后还能继续选它（可重复），直到路径和等于 `target`（收集）或超过 `target`（剪枝）。

### 决策树（以 `candidates = [2,3,6,7]`, `target = 7` 为例，已排序）

```mermaid
graph TD
    R["已选 [] 剩 7"] --> A["已选 [2] 剩 5"]
    R --> B["已选 [3] 剩 4"]
    R --> C["已选 [6] 剩 1 ［✗ 剪枝］"]
    R --> D["已选 [7] 剩 0 ✓"]

    A --> A1["已选 [2,2] 剩 3"]
    A --> A2["已选 [2,3] 剩 2 ［✗ 剪枝］"]
    A --> A3["已选 [2] 6 > 5 ［✗ 剪枝］"]

    A1 --> A11["已选 [2,2,2] 剩 1 ［✗ 剪枝］"]
    A1 --> A12["已选 [2,2,3] 剩 0 ✓"]
    A1 --> A13["已选 [2,2] 6 > 3 ［✗ 剪枝］"]

    B --> B1["已选 [3,3] 剩 1 ［✗ 剪枝］"]
    B --> B2["已选 [3] 6 > 4 ［✗ 剪枝］"]

    classDef normal fill:#eef4ff,stroke:#4a6fa5,color:#1f3a5f
    classDef ok fill:#e7f6ec,stroke:#2e7d32,color:#1b5e20
    classDef cut fill:#f5f5f5,stroke:#b0b7c3,color:#8a94a6

    class R,A,A1,B normal
    class D,A12 ok
    class C,A2,A3,A11,A13,B1,B2 cut
```

读法：

- 每个节点都标出**当前已选路径**和**剩余值**，例如 `已选 [2,2] 剩 3` 表示已选 `[2,2]`、还差 3；
- `［✗ 剪枝］` 表示不可行：`candidates[i] > remain` 时直接 `break`，不会是解；`6 > 5 ［✗ 剪枝］` 表示剩余 5 时候选 6 已超出；
- 绿色 `✓`：`remain == 0`，此时 `已选` 就是一组解。

> 渲染说明：GitHub 原生支持 Mermaid；VS Code / Trae 预览需安装 “Markdown Preview Mermaid Support” 之类的扩展，否则会显示成代码块。

从图上能直接看出两个结论：

- 只有 `[2,2,3]`、`[7]` 两条路径走到 `remain=0`；
- 左子树之外的分支大多在「剩余值不够」时立刻被剪掉，这正是排序 + `break` 的收益。

### 三个关键设计

1. **`start` 下标去重**：每层循环从 `start` 开始，保证组合内元素下标不降序。这样 `[2,3]` 只会以“先 2 后 3”出现一次，不会再出现“先 3 后 2”，从根源避免重复组合，比事后用 set 去重高效得多。
2. **递归传 `i` 不传 `i+1`**：因为同一个数字可以重复选，下一层仍从当前下标 `i` 开始；若传 `i+1` 就变成“每个元素最多用一次”（那是 40 题的写法）。
3. **排序后剪枝**：升序排序后，一旦 `candidates[i] > remain`，后面的更大，整个 `for` 循环直接 `break`。

### 代码

```go
func CombinationSum(candidates []int, target int) [][]int {
	sort.Ints(candidates)

	res := [][]int{}
	path := []int{}

	var dfs func(start, remain int)
	dfs = func(start, remain int) {
		if remain == 0 {
			res = append(res, append([]int(nil), path...)) // 拷贝快照
			return
		}
		for i := start; i < len(candidates); i++ {
			if candidates[i] > remain {
				break // 已排序，后面更大，剪枝
			}
			path = append(path, candidates[i])
			dfs(i, remain-candidates[i]) // 传 i：允许重复选
			path = path[:len(path)-1]    // 撤销选择
		}
	}

	dfs(0, target)
	return res
}
```

## 执行过程追踪

`candidates = [2,3,6,7]`, `target = 7`，排序后不变：

| 步骤 | path | remain | 动作 |
|------|------|--------|------|
| dfs(0,7) | [] | 7 | 选 2 |
| dfs(0,5) | [2] | 5 | 选 2 |
| dfs(0,3) | [2,2] | 3 | 选 2 → 2<3 继续；选 2 后 remain=1，下一层 2>1 break；回溯；选 3 |
| dfs(1,0) | [2,2,3] | 0 | ✅ 收集 `[2,2,3]` |
| 回溯到根 | … | … | 选 7 → remain=0 ✅ 收集 `[7]` |
| 最终 | | | `[[2,2,3],[7]]` |

## 复杂度分析

| 维度 | 复杂度 | 说明 |
|------|--------|------|
| 时间 | O(S) | S 为所有可行组合的元素总数；最坏指数级，但 target ≤ 40，数据量小 |
| 空间 | O(target) | 递归栈深度，每个元素最小 2，所以深度 ≤ target/2；不计输出 |

## 常见坑

### 坑 1：忘记排序，剪枝失效

不排序就不能在 `candidates[i] > remain` 时 `break`（后面可能还有更小的），只能改成 `continue`，少了剪枝但仍然正确。排序后剪枝才成立。

### 坑 2：递归传 `i+1`，导致无法重复选

本题允许重复选同一元素，必须传 `i`。传 `i+1` 是“每个元素最多用一次”的写法（对应 40 题）。

### 坑 3：`start` 写成 `0`，产生重复组合

每次从 0 开始会生成 `[2,3]` 和 `[3,2]` 两条内容相同的路径。必须用 `start` 限制只能选下标 ≥ 当前的元素。

### 坑 4：存结果没拷贝

`res = append(res, append([]int(nil), path...))` 必须拷贝。若直接 `append(res, path)`，回溯时 `path` 被改写，所有已存组合都会跟着变（和 0017 / 257 同一个坑）。

### 坑 5：剪枝用 `break` 但没排序

若数组无序，`break` 会漏掉后面更小的可行解。必须先 `sort.Ints`。

### 坑 6：`remain < 0` 的处理

用 `candidates[i] > remain` 在选之前判断，就不会进入 `remain < 0` 的递归；也可以在函数开头判 `remain < 0` return，两种都行，但前者剪枝更早。

---

## 与同类题的对比

| 题号 | 题目 | 元素能否重复选 | 关键区别 |
|------|------|---------------|----------|
| **39** | 组合总和 | ✅ 可重复 | 递归传 `i` |
| **40** | 组合总和 II | ❌ 每个最多一次，且候选有重复 | 递归传 `i+1`，同层需去重 |
| **216** | 组合总和 III | ❌ 1-9 每个最多一次，限定个数 k | 传 `i+1`，额外判 `len(path)==k` |
| **322** | 零钱兑换 | ✅ 可重复，但只求最少硬币数 | DP，不是回溯（回溯会超时） |

---

## 自测

```bash
make test PROBLEM=0039-combination-sum
```

测试覆盖：官方 3 个示例、单元素整除/不整除、含重复候选元素的去重、1000 次重复选取的大 target（校验组合和与合法性）。结果用集合化方式做无序匹配，不依赖返回顺序。
