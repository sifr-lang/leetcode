package main

import "testing"

func TestExample1(t *testing.T) {
	obj := Constructor("leetcode.com")
	obj.Visit("google.com")
	obj.Visit("facebook.com")
	obj.Visit("youtube.com")
	checkEqual(t, obj.Back(1), "facebook.com")
}

func TestExample2(t *testing.T) {
	obj := Constructor("leetcode.com")
	obj.Visit("google.com")
	obj.Visit("facebook.com")
	obj.Visit("youtube.com")
	obj.Back(1)
	checkEqual(t, obj.Back(1), "google.com")
}

func TestExample3(t *testing.T) {
	obj := Constructor("leetcode.com")
	obj.Visit("google.com")
	obj.Visit("facebook.com")
	obj.Visit("youtube.com")
	obj.Back(1)
	obj.Back(1)
	checkEqual(t, obj.Forward(1), "facebook.com")
}

func TestExample4(t *testing.T) {
	obj := Constructor("leetcode.com")
	obj.Visit("google.com")
	obj.Visit("facebook.com")
	obj.Visit("youtube.com")
	obj.Back(1)
	obj.Back(1)
	obj.Forward(1)
	obj.Visit("linkedin.com")
	checkEqual(t, obj.Forward(2), "linkedin.com")
}

func TestExample5(t *testing.T) {
	obj := Constructor("leetcode.com")
	obj.Visit("google.com")
	obj.Visit("facebook.com")
	obj.Visit("youtube.com")
	obj.Back(1)
	obj.Back(1)
	obj.Forward(1)
	obj.Visit("linkedin.com")
	obj.Forward(2)
	checkEqual(t, obj.Back(2), "google.com")
}

func TestExample6(t *testing.T) {
	obj := Constructor("leetcode.com")
	obj.Visit("google.com")
	obj.Visit("facebook.com")
	obj.Visit("youtube.com")
	obj.Back(1)
	obj.Back(1)
	obj.Forward(1)
	obj.Visit("linkedin.com")
	obj.Forward(2)
	obj.Back(2)
	checkEqual(t, obj.Back(7), "leetcode.com")
}
