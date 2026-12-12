package main

import (
	"strconv"
	"strings"
)

func tree2str(root *TreeNode) string {
	var b strings.Builder
	var visit func(*TreeNode)
	visit = func(node *TreeNode) {
		if node == nil {
			return
		}
		b.WriteString(strconv.Itoa(node.Val))
		if node.Left != nil || node.Right != nil {
			b.WriteByte('(')
			visit(node.Left)
			b.WriteByte(')')
		}
		if node.Right != nil {
			b.WriteByte('(')
			visit(node.Right)
			b.WriteByte(')')
		}
	}
	visit(root)
	return b.String()
}
