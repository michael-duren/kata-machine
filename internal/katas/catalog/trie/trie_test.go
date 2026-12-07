package trie

import "testing"

func TestTrie(t *testing.T) {
	tr := New()
	for _, w := range []string{"apple", "app", "apply", "bat", "bath", "app"} {
		tr.Insert(w)
	}
	for w, want := range map[string]bool{"apple": true, "app": true, "ap": false, "bath": true, "ba": false, "cat": false, "apples": false} {
		if got := tr.Search(w); got != want {
			t.Errorf("Search(%q) = %v; want %v", w, got, want)
		}
	}
	for p, want := range map[string]bool{"ap": true, "appl": true, "b": true, "c": false, "bathe": false, "": true} {
		if got := tr.StartsWith(p); got != want {
			t.Errorf("StartsWith(%q) = %v; want %v", p, got, want)
		}
	}
	for p, want := range map[string]int{"app": 4, "appl": 2, "ba": 2, "z": 0, "": 6} {
		if got := tr.CountPrefix(p); got != want {
			t.Errorf("CountPrefix(%q) = %d; want %d", p, got, want)
		}
	}
}

func TestEmptyTrie(t *testing.T) {
	tr := New()
	if tr.Search("a") || tr.StartsWith("a") || tr.CountPrefix("a") != 0 {
		t.Fatal("empty trie reported content")
	}
}
