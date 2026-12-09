package singlenumber

import "testing"

func TestSingleNumber(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want int
	}{
		{name: "case 1: 基础示例", nums: []int{2, 2, 1}, want: 1},
		{name: "case 2: 单次元素在中间", nums: []int{4, 1, 2, 1, 2}, want: 4},
		{name: "case 3: 只有一个元素", nums: []int{1}, want: 1},
		{name: "case 4: 负数", nums: []int{-1, -1, -2}, want: -2},
		{name: "case 5: 包含 0", nums: []int{0, 0, 7}, want: 7},
		{name: "case 6: 单次元素在末尾", nums: []int{1, 2, 3, 2, 1}, want: 3},
		{name: "case 7: 负数与正数混合", nums: []int{-3, -3, 5}, want: 5},
		{name: "case 8: 单次元素是 0", nums: []int{9, 9, 0}, want: 0},
		{name: "case 9: 单元素为 0", nums: []int{0}, want: 0},
		{name: "case 10: 长数组", nums: buildCase(5000, 12345), want: 12345},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// if got := SingleNumber(tt.nums); got != tt.want {
			// 	t.Errorf("SingleNumber(%v) = %d, want %d", tt.nums, got, tt.want)
			// }
			if got := SingleNumberByMap(tt.nums); got != tt.want {
				t.Errorf("SingleNumberByMap(%v) = %d, want %d", tt.nums, got, tt.want)
			}
		})
	}
}

// buildCase 构造 1..n 每个出现两次、再追加一个只出现一次的数，保证输入合法
func buildCase(n, single int) []int {
	nums := make([]int, 0, 2*n+1)
	for i := 1; i <= n; i++ {
		nums = append(nums, i, i)
	}
	return append(nums, single)
}
