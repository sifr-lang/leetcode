package main

func reverseKGroup(head *ListNode, k int) *ListNode {
	dummy := ListNode{Next: head}
	before := &dummy
	for {
		end := before
		for range k {
			end = end.Next
			if end == nil {
				return dummy.Next
			}
		}
		start, after := before.Next, end.Next
		prev, cur := after, start
		for cur != after {
			cur.Next, prev, cur = prev, cur, cur.Next
		}
		before.Next, before = prev, start
	}
}
