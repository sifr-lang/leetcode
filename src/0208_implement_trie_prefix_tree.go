package main

type Trie struct {
	children [26]*Trie
	end      bool
}

func Constructor() Trie { return Trie{} }

func (t *Trie) Insert(word string) {
	for _, c := range word {
		i := c - 'a'
		if t.children[i] == nil {
			t.children[i] = new(Trie)
		}
		t = t.children[i]
	}
	t.end = true
}

func (t *Trie) find(word string) *Trie {
	for _, c := range word {
		t = t.children[c-'a']
		if t == nil {
			break
		}
	}
	return t
}

func (t *Trie) Search(word string) bool {
	node := t.find(word)
	return node != nil && node.end
}

func (t *Trie) StartsWith(prefix string) bool { return t.find(prefix) != nil }
