package lettercomb

// phone 以数字下标直接取对应字母串，0/1 无字母留空。
var phone = []string{"", "", "abc", "def", "ghi", "jkl", "mno", "pqrs", "tuv", "wxyz"}

// LetterCombinations 返回数字字符串能表示的所有字母组合。
//
// 思路：回溯（DFS）。每一位数字有若干候选字母，依次选定一个，递归处理下一位，
// 处理完所有位就得到一个完整组合；回退时撤销当前选择，尝试下一个候选。
//
// 时间复杂度 O(3^m * 4^n)，m 是对应 3 个字母的数字个数，n 是对应 4 个字母的数字个数；
// 空间复杂度 O(len(digits))，递归栈 + 一条路径。
func LetterCombinations(digits string) []string {
	// 题目要求空输入返回空列表，而不是 ["" ]
	if digits == "" {
		return []string{}
	}

	res := []string{}
	var dfs func(idx int, path []byte)

	dfs = func(idx int, path []byte) {
		// 所有位都选完，得到一条完整组合
		if idx == len(digits) {
			res = append(res, string(path))
			return
		}

		letters := phone[digits[idx]-'0']
		for i := 0; i < len(letters); i++ {
			path = append(path, letters[i]) // 选择
			dfs(idx+1, path)                // 递归下一位
			path = path[:len(path)-1]       // 撤销选择，回溯
		}
	}

	dfs(0, make([]byte, 0, len(digits)))
	return res
}
