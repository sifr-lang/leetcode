package main

func reorderList(head *ListNode) {
	length := 0
	for p := head; p != nil; p = p.Next {
		length++
	}
	if length <= 2 {
		return
	}
	mid := head
	for range (length - 1) / 2 {
		mid = mid.Next
	}
	cur := mid.Next
	mid.Next = nil
	var second *ListNode
	for cur != nil {
		cur.Next, second, cur = second, cur, cur.Next
	}
	for first := head; second != nil; {
		next := first.Next
		first.Next = second
		second.Next, second = next, second.Next
		first = next
	}
}
