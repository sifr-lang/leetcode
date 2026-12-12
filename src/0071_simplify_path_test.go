package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, simplifyPath("/home/"), "/home")
}

func TestExample2(t *testing.T) {
	checkEqual(t, simplifyPath("/home//foo/"), "/home/foo")
}

func TestExample3(t *testing.T) {
	checkEqual(t, simplifyPath("/home/user/Documents/../Pictures"), "/home/user/Pictures")
}
