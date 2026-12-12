package main

import "sort"

type record struct {
	value string
	time  int
}

type TimeMap struct{ history map[string][]record }

func Constructor() TimeMap { return TimeMap{map[string][]record{}} }

func (m *TimeMap) Set(key, value string, timestamp int) {
	m.history[key] = append(m.history[key], record{value, timestamp})
}

func (m *TimeMap) Get(key string, timestamp int) string {
	items := m.history[key]
	i := sort.Search(len(items), func(i int) bool { return items[i].time > timestamp })
	if i == 0 {
		return ""
	}
	return items[i-1].value
}
