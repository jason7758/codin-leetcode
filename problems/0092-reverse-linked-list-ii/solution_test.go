package reversebetween

import (
	"reflect"
	"testing"
)

// buildList 用切片构造链表（dummy 节点写法）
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

func TestReverseBetween(t *testing.T) {
	tests := []struct {
		name  string
		nums  []int
		left  int
		right int
		want  []int
	}{
		{
			name:  "case 1: 区间在中间",
			nums:  []int{1, 2, 3, 4, 5},
			left:  2,
			right: 4,
			want:  []int{1, 4, 3, 2, 5},
		},
		{
			name:  "case 2: 区间从 1 开始（必须靠 dummy 才能正确处理）",
			nums:  []int{1, 2, 3, 4, 5},
			left:  1,
			right: 3,
			want:  []int{3, 2, 1, 4, 5},
		},
		{
			name:  "case 3: 区间到末尾",
			nums:  []int{1, 2, 3, 4, 5},
			left:  3,
			right: 5,
			want:  []int{1, 2, 5, 4, 3},
		},
		{
			name:  "case 4: 整个链表反转（等价于 206）",
			nums:  []int{1, 2, 3, 4, 5},
			left:  1,
			right: 5,
			want:  []int{5, 4, 3, 2, 1},
		},
		{
			name:  "case 5: 单节点",
			nums:  []int{5},
			left:  1,
			right: 1,
			want:  []int{5},
		},
		{
			name:  "case 6: 两节点全部反转",
			nums:  []int{3, 5},
			left:  1,
			right: 2,
			want:  []int{5, 3},
		},
		{
			name:  "case 7: left == right（区间只有一个节点，不变）",
			nums:  []int{1, 2, 3, 4, 5},
			left:  3,
			right: 3,
			want:  []int{1, 2, 3, 4, 5},
		},
		{
			name:  "case 8: 区间长度为 2",
			nums:  []int{1, 2, 3, 4, 5},
			left:  2,
			right: 3,
			want:  []int{1, 3, 2, 4, 5},
		},
		{
			name:  "case 9: 含负数",
			nums:  []int{-1, 0, 3, -5, 7},
			left:  2,
			right: 4,
			want:  []int{-1, -5, 3, 0, 7},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := listToSlice(ReverseBetween(buildList(tt.nums), tt.left, tt.right))
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ReverseBetween(%v, %d, %d) = %v, want %v",
					tt.nums, tt.left, tt.right, got, tt.want)
			}
		})
	}
}

// TestReverseBetweenNoCycle 校验反转后链表结构完整（没有断链、没有形成环）
func TestReverseBetweenNoCycle(t *testing.T) {
	nums := []int{1, 2, 3, 4, 5, 6, 7}
	head := ReverseBetween(buildList(nums), 2, 6)

	count := 0
	for cur := head; cur != nil; cur = cur.Next {
		count++
		if count > len(nums) {
			t.Fatalf("反转后的链表存在环或节点重复，遍历超过 %d 个节点仍未结束", len(nums))
		}
	}

	if count != len(nums) {
		t.Errorf("反转后节点数 = %d, want %d（可能断链导致节点丢失）", count, len(nums))
	}
}
