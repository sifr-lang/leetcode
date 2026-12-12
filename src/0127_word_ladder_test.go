package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, ladderLength("hit", "cog", []string{"hot", "dot", "dog", "lot", "log", "cog"}), 5)
}

func TestExample2(t *testing.T) {
	checkEqual(t, ladderLength("hit", "cog", []string{"hot", "dot", "dog", "lot", "log"}), 0)
}
