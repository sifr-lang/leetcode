package main

func mergeKLists(lists []*ListNode) *ListNode {
	if len(lists) == 0 {
		return nil
	}
	for len(lists) > 1 {
		merged := make([]*ListNode, 0, (len(lists)+1)/2)
		for i := 0; i < len(lists); i += 2 {
			head := lists[i]
			if i+1 < len(lists) {
				head = merge(head, lists[i+1])
			}
			merged = append(merged, head)
		}
		lists = merged
	}
	return lists[0]
}

func merge(a, b *ListNode) *ListNode {
	var dummy ListNode
	tail := &dummy
	for a != nil && b != nil {
		if a.Val < b.Val {
			tail.Next, a = a, a.Next
		} else {
			tail.Next, b = b, b.Next
		}
		tail = tail.Next
	}
	if a != nil {
		tail.Next = a
	} else {
		tail.Next = b
	}
	return dummy.Next
}
