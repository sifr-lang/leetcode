package main

import "testing"

func TestExample1(t *testing.T) {
	obj := Constructor()
	obj.Insert("apple")
	checkEqual(t, obj.Search("apple"), true)
}

func TestExample2(t *testing.T) {
	obj := Constructor()
	obj.Insert("apple")
	obj.Search("apple")
	checkEqual(t, obj.Search("app"), false)
}

func TestExample3(t *testing.T) {
	obj := Constructor()
	obj.Insert("apple")
	obj.Search("apple")
	obj.Search("app")
	checkEqual(t, obj.StartsWith("app"), true)
}

func TestExample4(t *testing.T) {
	obj := Constructor()
	obj.Insert("apple")
	obj.Search("apple")
	obj.Search("app")
	obj.StartsWith("app")
	obj.Insert("app")
	checkEqual(t, obj.Search("app"), true)
}
