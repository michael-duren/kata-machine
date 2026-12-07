package bst

import (
	"math/rand/v2"
	"slices"
	"testing"
)

func inorder(n *TreeNode, out []int) []int {
	if n == nil {
		return out
	}
	out = inorder(n.Left, out)
	out = append(out, n.Val)
	return inorder(n.Right, out)
}

func TestInsertSearchDelete(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	var root *TreeNode
	set := map[int]bool{}
	for range 300 {
		v := r.IntN(60)
		if r.IntN(3) == 0 {
			root = Delete(root, v)
			delete(set, v)
		} else {
			root = Insert(root, v)
			set[v] = true
		}
		var want []int
		for k := range set {
			want = append(want, k)
		}
		slices.Sort(want)
		if got := inorder(root, nil); !slices.Equal(got, want) {
			t.Fatalf("inorder = %v; want %v", got, want)
		}
	}
	for v := range 60 {
		n := Search(root, v)
		if set[v] != (n != nil) || (n != nil && n.Val != v) {
			t.Fatalf("Search(%d) = %v; in set: %v", v, n, set[v])
		}
	}
}

func TestDeleteRootWithTwoChildren(t *testing.T) {
	var root *TreeNode
	for _, v := range []int{5, 3, 6, 2, 4, 7} {
		root = Insert(root, v)
	}
	root = Delete(root, 5)
	if got := inorder(root, nil); !slices.Equal(got, []int{2, 3, 4, 6, 7}) {
		t.Fatalf("inorder = %v", got)
	}
	if Delete(nil, 1) != nil {
		t.Fatal("Delete(nil) != nil")
	}
}
