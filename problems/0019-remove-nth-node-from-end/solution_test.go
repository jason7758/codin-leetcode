package removenth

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

func TestRemoveNthFromEnd(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		n    int
		want []int
	}{
		{
			name: "case 1: 删倒数第 2 个（中间）",
			nums: []int{1, 2, 3, 4, 5},
			n:    2,
			want: []int{1, 2, 3, 5},
		},
		{
			name: "case 2: 单节点整体删空",
			nums: []int{1},
			n:    1,
			want: []int{},
		},
		{
			name: "case 3: 两节点删尾",
			nums: []int{1, 2},
			n:    1,
			want: []int{1},
		},
		{
			name: "case 4: 两节点删头",
			nums: []int{1, 2},
			n:    2,
			want: []int{2},
		},
		{
			name: "case 5: 删尾节点",
			nums: []int{1, 2, 3, 4, 5},
			n:    1,
			want: []int{1, 2, 3, 4},
		},
		{
			name: "case 6: 删头节点（n 等于链表长度，最考验 dummy）",
			nums: []int{1, 2, 3, 4, 5},
			n:    5,
			want: []int{2, 3, 4, 5},
		},
		{
			name: "case 7: 三节点删中间",
			nums: []int{1, 2, 3},
			n:    2,
			want: []int{1, 3},
		},
		{
			name: "case 8: 长链表删倒数第 5 个",
			nums: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
			n:    5,
			want: []int{1, 2, 3, 4, 5, 7, 8, 9, 10},
		},
		{
			name: "case 9: 值重复",
			nums: []int{1, 1, 1, 1},
			n:    3,
			want: []int{1, 1, 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := listToSlice(RemoveNthFromEnd(buildList(tt.nums), tt.n))
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("RemoveNthFromEnd(%v, %d) = %v, want %v", tt.nums, tt.n, got, tt.want)
			}
		})
	}
}

// TestRemoveNthFromEndNoCycle 校验删除后链表结构完整（没有断链、没有成环）
func TestRemoveNthFromEndNoCycle(t *testing.T) {
	nums := []int{1, 2, 3, 4, 5, 6, 7}
	head := RemoveNthFromEnd(buildList(nums), 4)

	count := 0
	for cur := head; cur != nil; cur = cur.Next {
		count++
		if count > len(nums) {
			t.Fatalf("删除后的链表存在环，遍历超过 %d 个节点仍未结束", len(nums))
		}
	}

	if count != len(nums)-1 {
		t.Errorf("删除后节点数 = %d, want %d（可能断链导致节点丢失）", count, len(nums)-1)
	}
}
