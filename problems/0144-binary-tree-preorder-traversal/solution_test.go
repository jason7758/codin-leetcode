package preorder

import (
	"reflect"
	"testing"
)

type preorderCase struct {
	name string
	root *TreeNode
	want []int
}

func TestPreorderTraversal(t *testing.T) {
	tests := []preorderCase{
		{name: "case 1: LeetCode 示例 1", root: build(1, nil, 2, 3), want: []int{1, 2, 3}},
		{name: "case 2: 空树", root: nil, want: []int{}},
		{name: "case 3: 单节点", root: &TreeNode{Val: 1}, want: []int{1}},
		{name: "case 4: 完全二叉树", root: build(1, 2, 3, 4, 5, 6, 7), want: []int{1, 2, 4, 5, 3, 6, 7}},
		{name: "case 5: 只有左链", root: build(1, 2, nil, 3), want: []int{1, 2, 3}},
		{name: "case 6: 只有右链", root: build(1, nil, 2, nil, 3), want: []int{1, 2, 3}},
		{name: "case 7: 负数值", root: build(-1, -2, -3), want: []int{-1, -2, -3}},
		{name: "case 8: 不平衡树", root: build(1, 2, 3, 4, nil, nil, 5), want: []int{1, 2, 4, 3, 5}},
		{name: "case 9: 10000 节点右链", root: chain(10000), want: seq(10000)},
	}

	t.Run("递归", func(t *testing.T) {
		runPreorderTests(t, PreorderTraversal, tests)
	})
	// t.Run("迭代", func(t *testing.T) {
	// 	runPreorderTests(t, PreorderTraversalIterative, tests)
	// })
}

func runPreorderTests(t *testing.T, fn func(*TreeNode) []int, tests []preorderCase) {
	t.Helper()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := fn(tt.root); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("preorder = %v, want %v", got, tt.want)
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

// chain 构造 n 个节点、全部挂在右指针上的单链，值为 1..n
func chain(n int) *TreeNode {
	if n == 0 {
		return nil
	}

	root := &TreeNode{Val: 1}
	cur := root
	for i := 2; i <= n; i++ {
		cur.Right = &TreeNode{Val: i}
		cur = cur.Right
	}
	return root
}

// seq 返回 1..n 的切片，用作单链的前序期望结果
func seq(n int) []int {
	res := make([]int, n)
	for i := range res {
		res[i] = i + 1
	}
	return res
}
