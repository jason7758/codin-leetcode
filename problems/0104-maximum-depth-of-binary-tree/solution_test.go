package maxdepth

import "testing"

func TestMaxDepth(t *testing.T) {
	tests := []struct {
		name string
		root *TreeNode
		want int
	}{
		{name: "case 1: LeetCode 示例 1", root: build(3, 9, 20, nil, nil, 15, 7), want: 3},
		{name: "case 2: LeetCode 示例 2", root: build(1, nil, 2), want: 2},
		{name: "case 3: 空树", root: nil, want: 0},
		{name: "case 4: 单节点", root: &TreeNode{Val: 1}, want: 1},
		{name: "case 5: 只有左链", root: chain(5, true), want: 5},
		{name: "case 6: 只有右链", root: chain(5, false), want: 5},
		{name: "case 7: 完全平衡树", root: build(1, 2, 3, 4, 5, 6, 7), want: 3},
		{name: "case 8: 左子树更深", root: build(1, 2, nil, 3, nil, 4), want: 4},
		{name: "case 9: 10000 节点链", root: chain(10000, true), want: 10000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := MaxDepth(tt.root); got != tt.want {
				t.Errorf("MaxDepth() = %d, want %d", got, tt.want)
			}
		})
	}
}

// build 按 LeetCode 层序数组构造二叉树，nil 表示空节点
func build(vals ...any) *TreeNode {
	if len(vals) == 0 || vals[0] == nil {
		return nil
	}

	root := &TreeNode{Val: vals[0].(int)}
	queue := []*TreeNode{root}
	idx := 1

	for len(queue) > 0 && idx < len(vals) {
		node := queue[0]
		queue = queue[1:]

		if idx < len(vals) && vals[idx] != nil {
			node.Left = &TreeNode{Val: vals[idx].(int)}
			queue = append(queue, node.Left)
		}
		idx++

		if idx < len(vals) && vals[idx] != nil {
			node.Right = &TreeNode{Val: vals[idx].(int)}
			queue = append(queue, node.Right)
		}
		idx++
	}
	return root
}

// chain 构造 n 个节点的单链，left 为 true 时全部挂在左指针上
func chain(n int, left bool) *TreeNode {
	if n == 0 {
		return nil
	}

	root := &TreeNode{Val: 1}
	cur := root
	for i := 2; i <= n; i++ {
		node := &TreeNode{Val: i}
		if left {
			cur.Left = node
		} else {
			cur.Right = node
		}
		cur = node
	}
	return root
}
