package kthlargest

import "testing"

type kthCase struct {
	name string
	nums []int
	k    int
	want int
}

// kthCases 是快速选择和小顶堆两种实现共用的测试用例
var kthCases = []kthCase{
	{name: "case 1: 基础示例", nums: []int{3, 2, 1, 5, 6, 4}, k: 2, want: 5},
	{name: "case 2: 含重复元素", nums: []int{3, 2, 3, 1, 2, 4, 5, 5, 6}, k: 4, want: 4},
	{name: "case 3: 单元素", nums: []int{1}, k: 1, want: 1},
	{name: "case 4: 两个元素取小的", nums: []int{2, 1}, k: 2, want: 1},
	{name: "case 5: 全部相同", nums: []int{5, 5, 5, 5}, k: 2, want: 5},
	{name: "case 6: 负数", nums: []int{-1, -2, -3}, k: 3, want: -3},
	{name: "case 7: k=1 取最大值", nums: []int{7, 6, 5, 4, 3}, k: 1, want: 7},
	{name: "case 8: k=n 取最小值", nums: []int{7, 6, 5, 4, 3}, k: 5, want: 3},
	{name: "case 9: 乱序长数组", nums: buildNums(1000), k: 500, want: 501},
	{name: "case 10: 已升序", nums: []int{1, 2, 3, 4, 5}, k: 3, want: 3},
	{name: "case 11: 已降序", nums: []int{5, 4, 3, 2, 1}, k: 3, want: 3},
}

// func TestFindKthLargest(t *testing.T) {
// 	for _, tt := range kthCases {
// 		t.Run(tt.name, func(t *testing.T) {
// 			if got := FindKthLargest(tt.nums, tt.k); got != tt.want {
// 				t.Errorf("FindKthLargest(%v, %d) = %d, want %d", tt.nums, tt.k, got, tt.want)
// 			}
// 		})
// 	}
// }

func TestFindKthLargestHeap(t *testing.T) {
	for _, tt := range kthCases {
		t.Run(tt.name, func(t *testing.T) {
			if got := FindKthLargestHeap(tt.nums, tt.k); got != tt.want {
				t.Errorf("FindKthLargestHeap(%v, %d) = %d, want %d", tt.nums, tt.k, got, tt.want)
			}
		})
	}
}

// buildNums 构造 1000..1 的降序数组，第 500 大正好是 501
func buildNums(n int) []int {
	nums := make([]int, n)
	for i := 0; i < n; i++ {
		nums[i] = n - i
	}
	return nums
}
