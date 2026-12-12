package main

func isPalindrome(head *ListNode) bool {
	var values []int
	for p := head; p != nil; p = p.Next {
		values = append(values, p.Val)
	}
	for l, r := 0, len(values)-1; l < r; l, r = l+1, r-1 {
		if values[l] != values[r] {
			return false
		}
	}
	return true
}
