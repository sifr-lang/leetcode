package main

import "slices"

type MyLinkedList struct{ values []int }

func Constructor() MyLinkedList { return MyLinkedList{} }

func (l *MyLinkedList) Get(index int) int {
	if index < 0 || index >= len(l.values) {
		return -1
	}
	return l.values[index]
}

func (l *MyLinkedList) AddAtHead(val int) { l.AddAtIndex(0, val) }

func (l *MyLinkedList) AddAtTail(val int) { l.values = append(l.values, val) }

func (l *MyLinkedList) AddAtIndex(index, val int) {
	if index <= len(l.values) {
		l.values = slices.Insert(l.values, max(index, 0), val)
	}
}

func (l *MyLinkedList) DeleteAtIndex(index int) {
	if index >= 0 && index < len(l.values) {
		l.values = slices.Delete(l.values, index, index+1)
	}
}
