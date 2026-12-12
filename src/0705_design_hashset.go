package main

import "slices"

type MyHashSet struct {
	buckets [][]int
	size    int
}

func Constructor() MyHashSet { return MyHashSet{buckets: make([][]int, 8)} }

func (s *MyHashSet) Contains(key int) bool {
	return slices.Contains(s.buckets[key%len(s.buckets)], key)
}

func (s *MyHashSet) Add(key int) {
	if s.Contains(key) {
		return
	}
	i := key % len(s.buckets)
	s.buckets[i] = append(s.buckets[i], key)
	s.size++
	if 4*s.size > 3*len(s.buckets) {
		buckets := make([][]int, len(s.buckets)*2)
		for _, bucket := range s.buckets {
			for _, x := range bucket {
				j := x % len(buckets)
				buckets[j] = append(buckets[j], x)
			}
		}
		s.buckets = buckets
	}
}

func (s *MyHashSet) Remove(key int) {
	i := key % len(s.buckets)
	bucket := s.buckets[i]
	if j := slices.Index(bucket, key); j >= 0 {
		bucket[j] = bucket[len(bucket)-1]
		s.buckets[i] = bucket[:len(bucket)-1]
		s.size--
	}
}
