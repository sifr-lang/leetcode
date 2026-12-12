package main

import (
	"strconv"
	"strings"
)

type Codec struct{}

func Constructor() Codec { return Codec{} }

func (Codec) Serialize(root *TreeNode) string {
	var tokens []string
	var visit func(*TreeNode)
	visit = func(node *TreeNode) {
		if node == nil {
			tokens = append(tokens, "N")
			return
		}
		tokens = append(tokens, strconv.Itoa(node.Val))
		visit(node.Left)
		visit(node.Right)
	}
	visit(root)
	return strings.Join(tokens, ",")
}

func (Codec) Deserialize(data string) *TreeNode {
	tokens := strings.Split(data, ",")
	var read func() *TreeNode
	read = func() *TreeNode {
		token := tokens[0]
		tokens = tokens[1:]
		if token == "N" {
			return nil
		}
		v, err := strconv.Atoi(token)
		if err != nil {
			panic(err)
		}
		return &TreeNode{v, read(), read()}
	}
	return read()
}
