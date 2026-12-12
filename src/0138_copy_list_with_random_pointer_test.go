package main

import "testing"

func TestExample1(t *testing.T) {
	checkRows(t,
		randomPairs(copyRandomList(randomList([][]int{{7, -1}, {13, 0}, {11, 4}, {10, 2}, {1, 0}}))),
		[][]int{{7, -1}, {13, 0}, {11, 4}, {10, 2}, {1, 0}},
	)
}

func TestExample2(t *testing.T) {
	checkRows(t, randomPairs(copyRandomList(randomList([][]int{{1, 1}, {2, 1}}))), [][]int{{1, 1}, {2, 1}})
}

func TestExample3(t *testing.T) {
	checkRows(t, randomPairs(copyRandomList(randomList([][]int{{3, -1}, {3, 0}, {3, -1}}))), [][]int{{3, -1}, {3, 0}, {3, -1}})
}

func randomList(spec [][]int) *Node {
	if len(spec) == 0 {
		return nil
	}
	nodes := make([]Node, len(spec))
	for i, pair := range spec {
		nodes[i].Val = pair[0]
		if i+1 < len(spec) {
			nodes[i].Next = &nodes[i+1]
		}
		if pair[1] >= 0 {
			nodes[i].Random = &nodes[pair[1]]
		}
	}
	return &nodes[0]
}

func randomPairs(head *Node) [][]int {
	indices := map[*Node]int{nil: -1}
	for n := head; n != nil; n = n.Next {
		indices[n] = len(indices) - 1
	}
	var pairs [][]int
	for n := head; n != nil; n = n.Next {
		i, ok := indices[n.Random]
		if !ok {
			panic("random link outside copy")
		}
		pairs = append(pairs, []int{n.Val, i})
	}
	return pairs
}
