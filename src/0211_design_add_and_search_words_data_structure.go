package main

type WordDictionary struct {
	children [26]*WordDictionary
	end      bool
}

func Constructor() WordDictionary { return WordDictionary{} }

func (d *WordDictionary) AddWord(word string) {
	for _, c := range word {
		i := c - 'a'
		if d.children[i] == nil {
			d.children[i] = new(WordDictionary)
		}
		d = d.children[i]
	}
	d.end = true
}

func (d *WordDictionary) Search(word string) bool {
	for i, c := range word {
		if c == '.' {
			for _, child := range d.children {
				if child != nil && child.Search(word[i+1:]) {
					return true
				}
			}
			return false
		}
		d = d.children[c-'a']
		if d == nil {
			return false
		}
	}
	return d.end
}
