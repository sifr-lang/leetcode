package main

import "container/heap"

type tweet struct{ time, id, user, index int }

type Twitter struct {
	clock     int
	posts     map[int][]tweet
	following map[int]map[int]bool
}

func Constructor() Twitter {
	return Twitter{posts: map[int][]tweet{}, following: map[int]map[int]bool{}}
}

func (t *Twitter) PostTweet(user, id int) {
	t.clock++
	t.posts[user] = append(t.posts[user], tweet{t.clock, id, user, len(t.posts[user])})
}

func (t *Twitter) Follow(user, other int) {
	if t.following[user] == nil {
		t.following[user] = map[int]bool{}
	}
	t.following[user][other] = true
}

func (t *Twitter) Unfollow(user, other int) { delete(t.following[user], other) }

func (t *Twitter) GetNewsFeed(user int) []int {
	t.Follow(user, user)
	var feed timeline
	for other := range t.following[user] {
		posts := t.posts[other]
		if len(posts) > 0 {
			heap.Push(&feed, posts[len(posts)-1])
		}
	}
	var result []int
	for len(feed) > 0 && len(result) < 10 {
		post := heap.Pop(&feed).(tweet)
		result = append(result, post.id)
		if post.index > 0 {
			heap.Push(&feed, t.posts[post.user][post.index-1])
		}
	}
	return result
}

type timeline []tweet

func (h timeline) Len() int { return len(h) }

func (h timeline) Less(i, j int) bool { return h[i].time > h[j].time }

func (h timeline) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *timeline) Push(x any) { *h = append(*h, x.(tweet)) }

func (h *timeline) Pop() any {
	a := *h
	x := a[len(a)-1]
	*h = a[:len(a)-1]
	return x
}
