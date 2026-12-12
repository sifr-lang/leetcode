package main

import "testing"

func TestExample1(t *testing.T) {
	lists := []*ListNode{list(1, 4, 5), list(1, 3, 4), list(2, 6)}
	checkEqual(t, listText(mergeKLists(lists)), "1->1->2->3->4->4->5->6")
}

func TestExample2(t *testing.T) {
	checkEqual(t, mergeKLists([]*ListNode{}), nil)
}
