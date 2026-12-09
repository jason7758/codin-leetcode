package maxdepth

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func MaxDepth(root *TreeNode) int {
	var dfs func(node *TreeNode, depth int)

	best := 0

	dfs = func(node *TreeNode, depth int) {
		if node == nil {
			return
		}
		depth++
		if depth > best {
			best = depth
		}
		dfs(node.Left, depth)
		dfs(node.Right, depth)
	}

	dfs(root, 0)
	return best

}
