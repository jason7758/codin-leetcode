package binarytreepaths

import (
	"reflect"
	"testing"
)

func TestAllLongestPaths(t *testing.T) {
	tests := []struct {
		name string
		root *TreeNode
		want [][]int
	}{
		{
			name: "题目示例：两条等长最长路径",
			root: &TreeNode{
				Val: 1,
				Left: &TreeNode{
					Val:   2,
					Left:  &TreeNode{Val: 4},
					Right: &TreeNode{Val: 5, Left: &TreeNode{Val: 7}},
				},
				Right: &TreeNode{
					Val:   3,
					Right: &TreeNode{Val: 6, Left: &TreeNode{Val: 8}},
				},
			},
			want: [][]int{{1, 2, 5, 7}, {1, 3, 6, 8}},
		},
		{
			name: "空树",
			root: nil,
			want: [][]int{},
		},
		{
			name: "单节点",
			root: &TreeNode{Val: 1},
			want: [][]int{{1}},
		},
		{
			name: "左右等长，两条路径",
			root: &TreeNode{
				Val:   1,
				Left:  &TreeNode{Val: 2},
				Right: &TreeNode{Val: 3},
			},
			want: [][]int{{1, 2}, {1, 3}},
		},
		{
			name: "单链：只有一条路径",
			root: &TreeNode{
				Val:  1,
				Left: &TreeNode{Val: 2, Left: &TreeNode{Val: 3}},
			},
			want: [][]int{{1, 2, 3}},
		},
		{
			name: "左侧子树更深，且同子树下有多条",
			root: &TreeNode{
				Val: 1,
				Left: &TreeNode{
					Val:   2,
					Left:  &TreeNode{Val: 4},
					Right: &TreeNode{Val: 5},
				},
				Right: &TreeNode{Val: 3},
			},
			want: [][]int{{1, 2, 4}, {1, 2, 5}},
		},
		{
			name: "右侧子树更深，且同子树下有多条",
			root: &TreeNode{
				Val:  1,
				Left: &TreeNode{Val: 2},
				Right: &TreeNode{
					Val:   3,
					Left:  &TreeNode{Val: 4},
					Right: &TreeNode{Val: 5},
				},
			},
			want: [][]int{{1, 3, 4}, {1, 3, 5}},
		},
		{
			name: "节点值为负数",
			root: &TreeNode{
				Val:   1,
				Left:  &TreeNode{Val: -2},
				Right: &TreeNode{Val: -3},
			},
			want: [][]int{{1, -2}, {1, -3}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := AllLongestPaths(tt.root)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("AllLongestPaths() = %v, want %v", got, tt.want)
			}
		})
	}
}
