package preorder

type TreeNode struct {
	val   int
	Left  *TreeNode
	Right *TreeNode
}

func PreorderTraversal(root *TreeNode) []int {

	var dfs func(*TreeNode)
	res := []int{}

	dfs = func(node *TreeNode) {
		if node == nil {
			return
		}
		res = append(res, node.val)
		dfs(node.Left)
		dfs(node.Right)
	}
	dfs(root)

	return res
}
