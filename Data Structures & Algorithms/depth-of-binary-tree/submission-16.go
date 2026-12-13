/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

type Frame struct {
	node *TreeNode
	depth int
}

func maxDepth(root *TreeNode) int {
	if root == nil {
		return 0
	}
	stack := []*Frame{{node: root, depth: 1}}
	maxDepth := 0

	for len(stack) > 0 {
		n := len(stack) - 1
		temp := stack[n]
		stack = stack[:n]

		node := temp.node
		depth := temp.depth

		maxDepth = max(maxDepth, depth)

		if node.Left != nil {
			stack = append(stack, &Frame{node: node.Left, depth: depth + 1})
		}
		if node.Right != nil {
			stack = append(stack, &Frame{node: node.Right, depth: depth + 1})
		}
	}

	return maxDepth
}
