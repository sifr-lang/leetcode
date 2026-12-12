package main

func getIntersectionNode(a, b *ListNode) *ListNode {
	seen := map[*ListNode]bool{}
	for ; a != nil; a = a.Next {
		seen[a] = true
	}
	for ; b != nil; b = b.Next {
		if seen[b] {
			return b
		}
	}
	return nil
}
