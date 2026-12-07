package katas

import (
	"bytes"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCatalogMatchesDirectories(t *testing.T) {
	entries, err := fs.ReadDir(files, "catalog")
	if err != nil {
		t.Fatal(err)
	}
	dirs := map[string]bool{}
	for _, e := range entries {
		dirs[e.Name()] = true
	}
	ids := map[string]bool{}
	for _, k := range All() {
		if !dirs[k.Pkg] {
			t.Errorf("kata %s has no catalog/%s directory", k.ID, k.Pkg)
		}
		if ids[k.ID] {
			t.Errorf("duplicate kata ID %s", k.ID)
		}
		ids[k.ID] = true
		delete(dirs, k.Pkg)
		if k.Title == "" || k.Category == "" {
			t.Errorf("kata %s is missing a title or category", k.ID)
		}
	}
	for d := range dirs {
		t.Errorf("catalog/%s is not registered in the catalog", d)
	}
}

func TestFindAndCategories(t *testing.T) {
	if k, ok := Find("union-find"); !ok || k.Pkg != "unionfind" {
		t.Fatalf("Find(union-find) = %+v, %v", k, ok)
	}
	if k, ok := Find("unionfind"); !ok || k.ID != "union-find" {
		t.Fatalf("Find(unionfind) = %+v, %v", k, ok)
	}
	if _, ok := Find("nope"); ok {
		t.Fatal("Find(nope) succeeded")
	}
	total := 0
	for _, c := range Categories() {
		got := InCategory(c)
		if len(got) == 0 {
			t.Errorf("category %s is empty", c)
		}
		total += len(got)
	}
	if total != len(All()) {
		t.Fatalf("categories cover %d katas; want %d", total, len(All()))
	}
	if InCategory("nope") != nil {
		t.Fatal("unknown category returned katas")
	}
}

func TestStubShape(t *testing.T) {
	k, _ := Find("lru-cache")
	stub, err := k.Stub(true)
	if err != nil {
		t.Fatal(err)
	}
	s := string(stub)
	for _, want := range []string{"package lrucache", "type LRUCache struct{}", "func New(capacity int) *LRUCache {", "func (c *LRUCache) Get(key int) (int, bool) {", "return 0, false", "// TODO: implement", "// LRUCache is"} {
		if !strings.Contains(s, want) {
			t.Errorf("stub missing %q:\n%s", want, s)
		}
	}
	for _, banned := range []string{"type entry", "unlink", "pushFront", "map[int]"} {
		if strings.Contains(s, banned) {
			t.Errorf("stub leaks %q:\n%s", banned, s)
		}
	}
}

func TestStubKeepsPlainTypesAndConstants(t *testing.T) {
	k, _ := Find("bellman-ford")
	stub, err := k.Stub(true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(stub), "const Inf = 1<<63 - 1") {
		t.Errorf("stub lost exported constant:\n%s", stub)
	}
	k, _ = Find("reverse-list")
	stub, err = k.Stub(true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(stub), "Next *ListNode") {
		t.Errorf("stub lost ListNode fields:\n%s", stub)
	}
}

func TestStubZeroValues(t *testing.T) {
	src := []byte(`package z

func A() ([]int, *int, map[int]int, [2]int, string, bool, float64, error, any) { return nil, nil, nil, [2]int{}, "", false, 0, nil, nil }

func B() (n int) { return 1 }

func C() {}
`)
	stub, err := Stub(src, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"return nil, nil, nil, [2]int{}, \"\", false, 0, nil, nil", "func B() (n int) {\n\t// TODO: implement\n\treturn\n}", "func C() {\n\t// TODO: implement\n}"} {
		if !strings.Contains(string(stub), want) {
			t.Errorf("stub missing %q:\n%s", want, stub)
		}
	}
}

func TestStubHints(t *testing.T) {
	src := []byte(`package h

// F does a thing.
// Template: secret recipe.
func F() {}

// G does another thing. Template: hidden.
func G() {}
`)
	with, err := Stub(src, true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(with), "secret recipe") {
		t.Errorf("hints dropped with hints on:\n%s", with)
	}
	without, err := Stub(src, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, banned := range []string{"Template", "secret", "hidden"} {
		if strings.Contains(string(without), banned) {
			t.Errorf("hint %q kept with hints off:\n%s", banned, without)
		}
	}
	for _, want := range []string{"// F does a thing.\nfunc F()", "// G does another thing.\nfunc G()"} {
		if !strings.Contains(string(without), want) {
			t.Errorf("stub missing %q:\n%s", want, without)
		}
	}
}

func TestStubRejectsInvalidSource(t *testing.T) {
	if _, err := Stub([]byte("not go"), true); err == nil {
		t.Fatal("Stub accepted invalid source")
	}
}

func TestStubsCompileAgainstTests(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles every stub with the go tool")
	}
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go tool not on PATH")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module stubcheck\n\ngo 1.26\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for i, k := range All() {
		stub, err := k.Stub(i%2 == 0)
		if err != nil {
			t.Fatalf("%s: %v", k.ID, err)
		}
		test, err := k.Test()
		if err != nil {
			t.Fatal(err)
		}
		pkgDir := filepath.Join(dir, k.Pkg)
		if err := os.MkdirAll(pkgDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(pkgDir, k.Pkg+".go"), stub, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(pkgDir, k.Pkg+"_test.go"), test, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command(goTool, "vet", "./...")
	cmd.Dir = dir
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Run(); err != nil {
		t.Fatalf("stubs do not compile with their tests: %v\n%s", err, out.String())
	}
}
