package reverselist

import (
	"reflect"
	"testing"
)

// buildList 用切片构造链表（dummy 节点写法，避免大量判空）
func buildList(nums []int) *ListNode {
	dummy := &ListNode{}
	cur := dummy
	for _, v := range nums {
		cur.Next = &ListNode{Val: v}
		cur = cur.Next
	}
	return dummy.Next
}

// listToSlice 把链表转回切片，方便断言
func listToSlice(head *ListNode) []int {
	out := []int{}
	for cur := head; cur != nil; cur = cur.Next {
		out = append(out, cur.Val)
	}
	return out
}

func TestReverseList(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want []int
	}{
		{
			name: "case 1: 多节点",
			nums: []int{1, 2, 3, 4, 5},
			want: []int{5, 4, 3, 2, 1},
		},
		{
			name: "case 2: 两节点",
			nums: []int{1, 2},
			want: []int{2, 1},
		},
		{
			name: "case 3: 单节点",
			nums: []int{1},
			want: []int{1},
		},
		{
			name: "case 4: 空链表",
			nums: []int{},
			want: []int{},
		},
		{
			name: "case 5: 含负数",
			nums: []int{-1, 0, 3, -5},
			want: []int{-5, 3, 0, -1},
		},
		{
			name: "case 6: 已回文结构",
			nums: []int{1, 2, 3, 2, 1},
			want: []int{1, 2, 3, 2, 1},
		},
		{
			name: "case 7: 全部相同",
			nums: []int{7, 7, 7},
			want: []int{7, 7, 7},
		},
		{
			name: "case 8: 长链表",
			nums: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
			want: []int{10, 9, 8, 7, 6, 5, 4, 3, 2, 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := listToSlice(ReverseList(buildList(tt.nums)))
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ReverseList(%v) = %v, want %v", tt.nums, got, tt.want)
			}
		})
	}
}

// TestReverseListNoCycle 额外校验：反转后不能出现环（next 指针必须能走到 nil）
func TestReverseListNoCycle(t *testing.T) {
	nums := []int{1, 2, 3, 4, 5}
	head := ReverseList(buildList(nums))

	count := 0
	for cur := head; cur != nil; cur = cur.Next {
		count++
		if count > len(nums) {
			t.Fatalf("反转后的链表存在环，遍历超过 %d 个节点仍未结束", len(nums))
		}
	}

	if count != len(nums) {
		t.Errorf("反转后节点数 = %d, want %d", count, len(nums))
	}
}
