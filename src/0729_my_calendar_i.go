package main

type booking struct {
	start, end  int
	left, right *booking
}

type MyCalendar struct{ root *booking }

func Constructor() MyCalendar { return MyCalendar{} }

func (c *MyCalendar) Book(start, end int) bool {
	link := &c.root
	for *link != nil {
		node := *link
		if end <= node.start {
			link = &node.left
		} else if start >= node.end {
			link = &node.right
		} else {
			return false
		}
	}
	*link = &booking{start: start, end: end}
	return true
}
