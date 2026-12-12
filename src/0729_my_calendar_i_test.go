package main

import "testing"

func TestExample1(t *testing.T) {
	obj := Constructor()
	checkEqual(t, obj.Book(10, 20), true)
}

func TestExample2(t *testing.T) {
	obj := Constructor()
	obj.Book(10, 20)
	checkEqual(t, obj.Book(15, 25), false)
}

func TestExample3(t *testing.T) {
	obj := Constructor()
	obj.Book(10, 20)
	obj.Book(15, 25)
	checkEqual(t, obj.Book(20, 30), true)
}
