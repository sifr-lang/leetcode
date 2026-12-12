package main

import "testing"

func TestExample1(t *testing.T) {
	codec := Constructor()
	url := "https://leetcode.com/problems/design-tinyurl"
	shortURL := codec.Encode(url)
	checkEqual(t, shortURL, "http://tinyurl.com/1")
}

func TestExample2(t *testing.T) {
	codec := Constructor()
	url := "https://leetcode.com/problems/design-tinyurl"
	shortURL := codec.Encode(url)
	checkEqual(t, codec.Decode(shortURL), url)
}

func TestExample3(t *testing.T) {
	codec := Constructor()
	url := "https://leetcode.com/problems/design-tinyurl"
	shortURL := codec.Encode(url)
	codec.Decode(shortURL)
	checkEqual(t, codec.Encode(url), shortURL)
}
