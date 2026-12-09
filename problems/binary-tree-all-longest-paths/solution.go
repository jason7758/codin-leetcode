package longestpaths

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func AllLongestPaths(root *TreeNode) [][]int {

	if root == nil {
		return [][]int{}
	}

	height := make(map[*TreeNode]int)

	var calcHeight func(node *TreeNode) int

	calcHeight = func(node *TreeNode) int {
		if node == nil {
			return 0
		}
		h := 1 + max(calcHeight(node.Left), calcHeight(node.Right))

		height[node] = h
		return h
	}
	calcHeight(root)

	path := []int{}
	res := [][]int{}

	var dfs func(node *TreeNode)
	dfs = func(node *TreeNode) {
		path = append(path, node.Val)

		if node.Left == nil && node.Right == nil {
			// 拷贝一份再存，否则后续回溯会改写已保存的路
			res = append(res, append([]int(nil), path...))
		} else {
			lh := height[node.Left]
			rh := height[node.Right]

			if lh >= rh {
				dfs(node.Left)
			}
			if rh >= lh {
				dfs(node.Right)
			}
		}

		path = path[:len(path)-1]
	}
	dfs(root)
	return res
}
