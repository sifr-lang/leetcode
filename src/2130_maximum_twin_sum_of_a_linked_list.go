package main

func pairSum(head *ListNode) int {
	var values []int
	for p := head; p != nil; p = p.Next {
		values = append(values, p.Val)
	}
	best := 0
	for i := range len(values) / 2 {
		best = max(best, values[i]+values[len(values)-1-i])
	}
	return best
}
