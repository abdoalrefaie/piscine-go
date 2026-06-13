package piscine

// BTreeApplyInorder applies the function f to each node in the binary tree
// using in-order traversal (left subtree, root, right subtree).
func BTreeApplyInorder(root *TreeNode, f func(...interface{}) (int, error)) {
	if root == nil {
		return
	}
	BTreeApplyInorder(root.Left, f)
	f(root.Data)
	BTreeApplyInorder(root.Right, f)
}