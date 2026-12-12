package main

import (
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Solutions share names and are tested one file at a time.
func checkEqual[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

// Go's nil and empty slices both represent an empty Python list.
// Compare elements in order unless the reference explicitly sorts them.
func checkSlice[T comparable](t *testing.T, got, want []T) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func checkRows[T comparable](t *testing.T, got, want [][]T) {
	t.Helper()
	if !slices.EqualFunc(got, want, slices.Equal[[]T]) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

type ListNode struct {
	Val  int
	Next *ListNode
}

func list(values ...int) *ListNode {
	var head *ListNode
	for _, v := range slices.Backward(values) {
		head = &ListNode{v, head}
	}
	return head
}

func listText(n *ListNode) string {
	if n == nil {
		return "None"
	}
	var values []string
	seen := map[*ListNode]bool{}
	for ; n != nil; n = n.Next {
		if seen[n] {
			return "<cycle>"
		}
		seen[n] = true
		values = append(values, strconv.Itoa(n.Val))
	}
	return strings.Join(values, "->")
}

type TreeNode struct {
	Val         int
	Left, Right *TreeNode
}

func treeText(n *TreeNode) string {
	if n == nil {
		return "None"
	}
	return strconv.Itoa(n.Val) + "(" + treeText(n.Left) + "," + treeText(n.Right) + ")"
}
