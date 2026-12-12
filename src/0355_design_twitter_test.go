package main

import "testing"

func TestExample1(t *testing.T) {
	obj := Constructor()
	obj.PostTweet(1, 5)
	checkSlice(t, obj.GetNewsFeed(1), []int{5})
}

func TestExample2(t *testing.T) {
	obj := Constructor()
	obj.PostTweet(1, 5)
	obj.GetNewsFeed(1)
	obj.Follow(1, 2)
	obj.PostTweet(2, 6)
	checkSlice(t, obj.GetNewsFeed(1), []int{6, 5})
}

func TestExample3(t *testing.T) {
	obj := Constructor()
	obj.PostTweet(1, 5)
	obj.GetNewsFeed(1)
	obj.Follow(1, 2)
	obj.PostTweet(2, 6)
	obj.GetNewsFeed(1)
	obj.Unfollow(1, 2)
	checkSlice(t, obj.GetNewsFeed(1), []int{5})
}
