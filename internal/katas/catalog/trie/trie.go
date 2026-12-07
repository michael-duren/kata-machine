// Package trie is the prefix tree kata.
package trie

// Trie stores lowercase ASCII words for exact and prefix lookups.
type Trie struct {
	root *node
}

type node struct {
	children [26]*node
	end      bool
	count    int
}

// New returns an empty trie.
func New() *Trie {
	return &Trie{root: &node{}}
}

// Insert adds word. Template: walk from the root creating missing children[c-'a'], mark the last node as a word end.
func (t *Trie) Insert(word string) {
	n := t.root
	for i := 0; i < len(word); i++ {
		c := word[i] - 'a'
		if n.children[c] == nil {
			n.children[c] = &node{}
		}
		n = n.children[c]
		n.count++
	}
	n.end = true
}

// Search reports whether word was inserted.
func (t *Trie) Search(word string) bool {
	n := t.walk(word)
	return n != nil && n.end
}

// StartsWith reports whether any inserted word begins with prefix.
func (t *Trie) StartsWith(prefix string) bool {
	return t.walk(prefix) != nil
}

// CountPrefix returns how many inserted words (with repeats) begin with prefix.
func (t *Trie) CountPrefix(prefix string) int {
	n := t.walk(prefix)
	switch n {
	case nil:
		return 0
	case t.root:
		total := 0
		for _, c := range n.children {
			if c != nil {
				total += c.count
			}
		}
		return total
	}
	return n.count
}

func (t *Trie) walk(s string) *node {
	n := t.root
	for i := 0; i < len(s) && n != nil; i++ {
		n = n.children[s[i]-'a']
	}
	return n
}
