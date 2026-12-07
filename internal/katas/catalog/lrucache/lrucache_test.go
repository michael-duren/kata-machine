package lrucache

import "testing"

func expect(t *testing.T, c *LRUCache, key, want int, wantOK bool) {
	t.Helper()
	got, ok := c.Get(key)
	if ok != wantOK || (ok && got != want) {
		t.Fatalf("Get(%d) = %d, %v; want %d, %v", key, got, ok, want, wantOK)
	}
}

func TestLRU(t *testing.T) {
	c := New(2)
	c.Put(1, 1)
	c.Put(2, 2)
	expect(t, c, 1, 1, true)
	c.Put(3, 3)
	expect(t, c, 2, 0, false)
	c.Put(4, 4)
	expect(t, c, 1, 0, false)
	expect(t, c, 3, 3, true)
	expect(t, c, 4, 4, true)
	if c.Len() != 2 {
		t.Fatalf("Len = %d; want 2", c.Len())
	}
}

func TestUpdateRefreshes(t *testing.T) {
	c := New(2)
	c.Put(1, 1)
	c.Put(2, 2)
	c.Put(1, 10)
	c.Put(3, 3)
	expect(t, c, 1, 10, true)
	expect(t, c, 2, 0, false)
	expect(t, c, 3, 3, true)
}

func TestCapacityOne(t *testing.T) {
	c := New(1)
	c.Put(1, 1)
	c.Put(2, 2)
	expect(t, c, 1, 0, false)
	expect(t, c, 2, 2, true)
	expect(t, New(3), 7, 0, false)
}
