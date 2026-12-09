package binarytreepaths

// TreeNode 是二叉树节点
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// AllLongestPaths 返回二叉树中所有「根到叶子」的最长路径
//
// 有多条长度相同的最长路径时全部返回，顺序按先序遍历（左子树在前）。
//
// 思路：两次 DFS
//  1. 后序遍历求出每个节点为根的子树高度（叶子高度为 1）
//  2. 从根出发，每次只走向「高度等于最大子高度」的孩子
//  3. 走到叶子时，把当前路径加入结果
func AllLongestPaths(root *TreeNode) [][]int {
	// TODO: 在这里写你的代码
	return [][]int{}
}
