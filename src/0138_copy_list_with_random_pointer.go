package main

type Node struct {
	Val          int
	Next, Random *Node
}

func copyRandomList(head *Node) *Node {
	copies := map[*Node]*Node{}
	for p := head; p != nil; p = p.Next {
		copies[p] = &Node{Val: p.Val}
	}
	for p := head; p != nil; p = p.Next {
		copies[p].Next = copies[p.Next]
		copies[p].Random = copies[p.Random]
	}
	return copies[head]
}
