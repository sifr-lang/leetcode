package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, lengthOfLastWord("Hello World"), 5)
}

func TestExample2(t *testing.T) {
	checkEqual(t, lengthOfLastWord("   fly me   to   the moon  "), 4)
}

func TestExample3(t *testing.T) {
	checkEqual(t, lengthOfLastWord("luffy is still joyboy"), 6)
}

func TestExample4(t *testing.T) {
	checkEqual(t, lengthOfLastWord("a"), 1)
}
