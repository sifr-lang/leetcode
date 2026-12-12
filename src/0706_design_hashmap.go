package main

import (
	"cmp"
	"slices"
)

type entry struct{ key, value int }

type MyHashMap struct{ buckets [][]entry }

func Constructor() MyHashMap { return MyHashMap{make([][]entry, 1031)} }

func (m *MyHashMap) find(key int) (*[]entry, int, bool) {
	bucket := &m.buckets[key%len(m.buckets)]
	i, ok := slices.BinarySearchFunc(*bucket, key, func(e entry, k int) int { return cmp.Compare(e.key, k) })
	return bucket, i, ok
}

func (m *MyHashMap) Put(key, value int) {
	b, i, ok := m.find(key)
	if ok {
		(*b)[i].value = value
	} else {
		*b = slices.Insert(*b, i, entry{key, value})
	}
}

func (m *MyHashMap) Get(key int) int {
	b, i, ok := m.find(key)
	if !ok {
		return -1
	}
	return (*b)[i].value
}

func (m *MyHashMap) Remove(key int) {
	b, i, ok := m.find(key)
	if ok {
		*b = slices.Delete(*b, i, i+1)
	}
}
