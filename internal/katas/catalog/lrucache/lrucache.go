// Package lrucache is the hash map plus doubly linked list kata.
package lrucache

// LRUCache is a fixed-capacity key/value cache that evicts the least recently used key.
type LRUCache struct {
	capacity   int
	items      map[int]*entry
	head, tail *entry
}

type entry struct {
	key, val   int
	prev, next *entry
}

// New returns an empty cache holding at most capacity (>= 1) keys.
// Template: map[key]*node plus sentinel head/tail; most recent sits right after head, evict tail.prev.
func New(capacity int) *LRUCache {
	head, tail := &entry{}, &entry{}
	head.next, tail.prev = tail, head
	return &LRUCache{capacity: capacity, items: map[int]*entry{}, head: head, tail: tail}
}

// Get returns the value for key and marks it most recently used; ok is false if absent.
func (c *LRUCache) Get(key int) (int, bool) {
	e, ok := c.items[key]
	if !ok {
		return 0, false
	}
	c.unlink(e)
	c.pushFront(e)
	return e.val, true
}

// Put sets key to val, marks it most recently used, and evicts the least recently used key when over capacity.
func (c *LRUCache) Put(key, val int) {
	if e, ok := c.items[key]; ok {
		e.val = val
		c.unlink(e)
		c.pushFront(e)
		return
	}
	e := &entry{key: key, val: val}
	c.items[key] = e
	c.pushFront(e)
	if len(c.items) > c.capacity {
		lru := c.tail.prev
		c.unlink(lru)
		delete(c.items, lru.key)
	}
}

// Len returns the number of cached keys.
func (c *LRUCache) Len() int {
	return len(c.items)
}

func (c *LRUCache) unlink(e *entry) {
	e.prev.next = e.next
	e.next.prev = e.prev
}

func (c *LRUCache) pushFront(e *entry) {
	e.prev, e.next = c.head, c.head.next
	c.head.next.prev = e
	c.head.next = e
}
