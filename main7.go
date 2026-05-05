package main

// type TreeNode struct {
// 	Val   int
// 	Left  *TreeNode
// 	Right *TreeNode
// }

func isBalanced(root *TreeNode) bool {
	var def func(r *TreeNode) int
	def = func(r *TreeNode) int {
		if r == nil {
			return 0
		}

		left := def(r.Left)
		right := def(r.Right)

		if left == -1 {
			return -1
		}
		if right == -1 {
			return -1
		}
		if abs(left-right) > 1 {
			return -1
		}
		if left > right {
			return left + 1
		}
		return right + 1
	}
	return def(root) != 1
}
func abs(l int) int {
	if l < 0 {
		return -l
	}
	return l
}
