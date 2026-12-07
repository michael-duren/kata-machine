package minheap

import (
	"math/rand/v2"
	"slices"
	"testing"
)

func TestHeapOrder(t *testing.T) {
	h := New()
	if _, ok := h.Pop(); ok {
		t.Fatal("Pop on empty heap returned ok")
	}
	if _, ok := h.Peek(); ok {
		t.Fatal("Peek on empty heap returned ok")
	}
	r := rand.New(rand.NewPCG(1, 2))
	var want []int
	for range 200 {
		v := r.IntN(100) - 50
		want = append(want, v)
		h.Push(v)
	}
	if h.Len() != 200 {
		t.Fatalf("Len = %d; want 200", h.Len())
	}
	slices.Sort(want)
	for i, w := range want {
		if p, ok := h.Peek(); !ok || p != w {
			t.Fatalf("Peek #%d = %d, %v; want %d", i, p, ok, w)
		}
		if got, ok := h.Pop(); !ok || got != w {
			t.Fatalf("Pop #%d = %d, %v; want %d", i, got, ok, w)
		}
	}
	if h.Len() != 0 {
		t.Fatalf("Len after drain = %d", h.Len())
	}
}

func TestInterleaved(t *testing.T) {
	h := New()
	h.Push(5)
	h.Push(3)
	if v, _ := h.Pop(); v != 3 {
		t.Fatalf("Pop = %d; want 3", v)
	}
	h.Push(1)
	h.Push(4)
	for _, want := range []int{1, 4, 5} {
		if v, _ := h.Pop(); v != want {
			t.Fatalf("Pop = %d; want %d", v, want)
		}
	}
}
