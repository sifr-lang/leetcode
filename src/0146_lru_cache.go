package main

import "slices"

type LRUCache struct {
	capacity int
	values   map[int]int
	order    []int
}

func Constructor(capacity int) LRUCache {
	return LRUCache{capacity: capacity, values: make(map[int]int)}
}

func (c *LRUCache) touch(key int) {
	if _, exists := c.values[key]; exists {
		i := slices.Index(c.order, key)
		c.order = slices.Delete(c.order, i, i+1)
	}
	c.order = append(c.order, key)
}

func (c *LRUCache) Get(key int) int {
	value, ok := c.values[key]
	if !ok {
		return -1
	}
	c.touch(key)
	return value
}

func (c *LRUCache) Put(key, value int) {
	c.touch(key)
	c.values[key] = value
	if len(c.order) > c.capacity {
		delete(c.values, c.order[0])
		c.order = c.order[1:]
	}
}
