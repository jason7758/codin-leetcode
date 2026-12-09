package linkedlistcycle

import "testing"

// buildCycleList 用切片构造链表，并把尾节点的 Next 指回下标 pos 的节点
//
//	pos = -1 表示无环
//	pos = 0  表示尾节点连回第 0 个节点
func buildCycleList(nums []int, pos int) *ListNode {
	if len(nums) == 0 {
		return nil
	}

	dummy := &ListNode{}
	cur := dummy
	nodes := make([]*ListNode, 0, len(nums))

	for _, v := range nums {
		cur.Next = &ListNode{Val: v}
		cur = cur.Next
		nodes = append(nodes, cur)
	}

	if pos >= 0 && pos < len(nodes) {
		cur.Next = nodes[pos] // 尾节点连回 pos 位置，形成环
	}

	return dummy.Next
}

func TestHasCycle(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		pos  int
		want bool
	}{
		{
			name: "case 1: 空链表",
			nums: []int{},
			pos:  -1,
			want: false,
		},
		{
			name: "case 2: 单节点无环",
			nums: []int{1},
			pos:  -1,
			want: false,
		},
		{
			name: "case 3: 单节点自环",
			nums: []int{1},
			pos:  0,
			want: true,
		},
		{
			name: "case 4: 两节点无环",
			nums: []int{1, 2},
			pos:  -1,
			want: false,
		},
		{
			name: "case 5: 两节点成环（尾连回头部）",
			nums: []int{1, 2},
			pos:  0,
			want: true,
		},
		{
			name: "case 6: 四节点，环在中间",
			nums: []int{3, 2, 0, -4},
			pos:  1,
			want: true,
		},
		{
			name: "case 7: 多节点无环",
			nums: []int{1, 2, 3, 4, 5, 6, 7, 8},
			pos:  -1,
			want: false,
		},
		{
			name: "case 8: 多节点整条成环",
			nums: []int{1, 2, 3, 4, 5, 6},
			pos:  0,
			want: true,
		},
		{
			name: "case 9: 值重复但无环（验证不能用 Val 判重）",
			nums: []int{1, 1, 1, 1},
			pos:  -1,
			want: false,
		},
		{
			name: "case 10: 长链表，环在最后",
			nums: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
			pos:  9,
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := HasCycle(buildCycleList(tt.nums, tt.pos))
			if got != tt.want {
				t.Errorf("HasCycle(nums=%v, pos=%d) = %v, want %v", tt.nums, tt.pos, got, tt.want)
			}
		})
	}
}

// TestHasCycleDoesNotHang 防御性测试：万一实现写成无限循环，这里会超时暴露出来
func TestHasCycleLargeInput(t *testing.T) {
	nums := make([]int, 1000)
	for i := range nums {
		nums[i] = i
	}

	if HasCycle(buildCycleList(nums, -1)) {
		t.Error("1000 个节点的无环链表被误判为有环")
	}
	if !HasCycle(buildCycleList(nums, 500)) {
		t.Error("1000 个节点、环在中间的链表未被检出")
	}
}
