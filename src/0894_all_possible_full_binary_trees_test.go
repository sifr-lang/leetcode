package main

import (
	"slices"
	"testing"
)

func TestExample1(t *testing.T) {
	checkSlice(t,
		sortedTreeStrings(allPossibleFBT(7)),
		[]string{
			"0(0(0(0(None,None),0(None,None)),0(None,None)),0(None,None))",
			"0(0(0(None,None),0(0(None,None),0(None,None))),0(None,None))",
			"0(0(0(None,None),0(None,None)),0(0(None,None),0(None,None)))",
			"0(0(None,None),0(0(0(None,None),0(None,None)),0(None,None)))",
			"0(0(None,None),0(0(None,None),0(0(None,None),0(None,None))))",
		},
	)
}

func TestExample2(t *testing.T) {
	checkSlice(t, sortedTreeStrings(allPossibleFBT(3)), []string{"0(0(None,None),0(None,None))"})
}

func sortedTreeStrings(trees []*TreeNode) []string {
	var out []string
	for _, root := range trees {
		out = append(out, treeText(root))
	}
	slices.Sort(out)
	return out
}
