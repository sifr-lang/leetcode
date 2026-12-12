package main

import "testing"

func TestExample1(t *testing.T) {
	obj := Constructor()
	obj.AddWord("bad")
	obj.AddWord("dad")
	obj.AddWord("mad")
	checkEqual(t, obj.Search("pad"), false)
}

func TestExample2(t *testing.T) {
	obj := Constructor()
	obj.AddWord("bad")
	obj.AddWord("dad")
	obj.AddWord("mad")
	obj.Search("pad")
	checkEqual(t, obj.Search("bad"), true)
}

func TestExample3(t *testing.T) {
	obj := Constructor()
	obj.AddWord("bad")
	obj.AddWord("dad")
	obj.AddWord("mad")
	obj.Search("pad")
	obj.Search("bad")
	checkEqual(t, obj.Search(".ad"), true)
}

func TestExample4(t *testing.T) {
	obj := Constructor()
	obj.AddWord("bad")
	obj.AddWord("dad")
	obj.AddWord("mad")
	obj.Search("pad")
	obj.Search("bad")
	obj.Search(".ad")
	checkEqual(t, obj.Search("b.."), true)
}
