package main

func deleteDuplicates(head *ListNode) *ListNode {
	if head == nil {
		return nil
	}
	head.Next = deleteDuplicates(head.Next)
	if head.Next != nil && head.Val == head.Next.Val {
		return head.Next
	}
	return head
}
