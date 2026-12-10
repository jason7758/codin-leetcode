package combinationsum

import "sort"

// CombinationSum 返回 candidates 中所有和为 target 的组合（每个元素可重复选取）。
//
// 回溯 + 剪枝：
//   - 用 start 下标保证组合内元素下标不降序，避免 [2,3] 与 [3,2] 这类顺序不同但内容相同的重复；
//   - 同一元素可重复选，所以下一层递归传 i 而不是 i+1；
//   - 先排序，当 candidates[i] > remain 时直接 break，剪掉更大的后续分支。
//
// 时间复杂度 O(S)，S 为所有可行组合的总元素个数；空间复杂度 O(target)（递归栈深度，不计输出）。
func CombinationSum(candidates []int, target int) [][]int {
	sort.Ints(candidates)

	res := [][]int{}
	path := []int{}

	var dfs func(start, remain int)
	dfs = func(start, remain int) {
		if remain == 0 {
			res = append(res, append([]int(nil), path...)) // 拷贝快照，避免回溯改写
			return
		}
		for i := start; i < len(candidates); i++ {
			if candidates[i] > remain {
				break // 已升序排序，后面更大，无需再试
			}
			path = append(path, candidates[i])
			dfs(i, remain-candidates[i]) // 传 i：允许重复选当前元素
			path = path[:len(path)-1]    // 撤销选择
		}
	}

	dfs(0, target)
	return res
}
