package katas

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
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
		if k.Title == "" || k.Section == "" || len(k.Problems) == 0 {
			t.Errorf("kata %s is missing a title, section, or problems", k.ID)
		}
	}
	for d := range dirs {
		t.Errorf("catalog/%s is not registered in the catalog", d)
	}
}

func TestEveryKataHasAGuide(t *testing.T) {
	for _, k := range All() {
		b, err := k.Guide()
		if err != nil {
			t.Errorf("%s: %v", k.ID, err)
			continue
		}
		g := string(b)
		if !strings.HasPrefix(g, "# ") || len(strings.Fields(g)) < 250 {
			t.Errorf("%s: guide needs a title and real content (%d words)", k.ID, len(strings.Fields(g)))
		}
		for _, section := range []string{"## What it is for", "## Spot it", "## The idea", "## Steps", "## Example", "## Complexity", "## Pitfalls", "## In this drill"} {
			if !strings.Contains(g, section) {
				t.Errorf("%s: guide missing %q", k.ID, section)
			}
		}
		src, err := k.Solution()
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range exportedFuncs(string(src)) {
			if !strings.Contains(g, "`"+name+"`") && !strings.Contains(g, "`"+name+"(") {
				t.Errorf("%s: guide does not explain %s", k.ID, name)
			}
		}
	}
}

func exportedFuncs(src string) []string {
	var out []string
	for _, line := range strings.Split(src, "\n") {
		rest, ok := strings.CutPrefix(line, "func ")
		if !ok {
			continue
		}
		if strings.HasPrefix(rest, "(") {
			recv := strings.Fields(rest)[1]
			recv = strings.TrimLeft(strings.TrimRight(recv, ")"), "*")
			if recv == "" || recv[0] < 'A' || recv[0] > 'Z' {
				continue
			}
			rest = rest[strings.Index(rest, ")")+2:]
		}
		name := rest[:strings.Index(rest, "(")]
		if name != "" && name[0] >= 'A' && name[0] <= 'Z' {
			out = append(out, name)
		}
	}
	return out
}

func TestFindAndSections(t *testing.T) {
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
	for _, s := range Sections() {
		got := InSection(s)
		if len(got) == 0 {
			t.Errorf("section %s is empty", s)
		}
		total += len(got)
	}
	if total != len(All()) {
		t.Fatalf("sections cover %d katas; want %d", total, len(All()))
	}
	if InSection("nope") != nil {
		t.Fatal("unknown section returned katas")
	}
}

func TestForProblem(t *testing.T) {
	ids := func(ks []Kata) []string {
		var out []string
		for _, k := range ks {
			out = append(out, k.ID)
		}
		return out
	}
	cases := map[string][]string{
		"daily temperatures": {"monotonic-stack"},
		"  KOKO ":            {"search-answer"},
		"course schedule ii": {"topo-sort", "cycle-detection"},
		"redundant":          {"union-find"},
	}
	for q, want := range cases {
		if got := ids(ForProblem(q)); !slices.Equal(got, want) {
			t.Errorf("ForProblem(%q) = %v; want %v", q, got, want)
		}
	}
	if got := ForProblem(""); len(got) != 0 {
		t.Errorf("empty query matched %v", got)
	}
	if got := ForProblem("no such problem"); len(got) != 0 {
		t.Errorf("unknown problem matched %v", got)
	}
}

func TestStubShape(t *testing.T) {
	k, _ := Find("union-find")
	stub, err := k.Stub("", true)
	if err != nil {
		t.Fatal(err)
	}
	s := string(stub)
	for _, want := range []string{"package unionfind", "type UnionFind struct{}", "func New(n int) *UnionFind {", "func (uf *UnionFind) Union(a, b int) bool {", "return false", "// TODO: implement", "// UnionFind tracks"} {
		if !strings.Contains(s, want) {
			t.Errorf("stub missing %q:\n%s", want, s)
		}
	}
	for _, banned := range []string{"parent []int", "size   []int", "uf.count--"} {
		if strings.Contains(s, banned) {
			t.Errorf("stub leaks %q:\n%s", banned, s)
		}
	}
}

func TestDijkstraStubProvidesHeap(t *testing.T) {
	k, _ := Find("dijkstra")
	stub, err := k.Stub("", true)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"type items []item", "func (h *items) Pop() any {", "func ShortestPaths(n int, edges [][3]int, src int) []int {\n\t// TODO: implement\n\treturn nil\n}"} {
		if !strings.Contains(string(stub), want) {
			t.Errorf("dijkstra stub missing %q:\n%s", want, stub)
		}
	}
}

func TestStubKeepsPlainTypesAndConstants(t *testing.T) {
	k, _ := Find("bellman-ford")
	stub, err := k.Stub("", true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(stub), "const Inf = 1<<63 - 1") {
		t.Errorf("stub lost exported constant:\n%s", stub)
	}
	k, _ = Find("reverse-list")
	stub, err = k.Stub("", true)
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

func TestStubKeepsProvidedCode(t *testing.T) {
	src := []byte(`package p

import "container/heap"

// item is an entry. Provided: kept.
type item struct{ v int }

// items is a heap. Provided: kept.
type items []item

func (h items) Len() int { return len(h) }

type secret struct{ x int }

func (s secret) Hidden() int { return s.x }

// helper sums. Provided: kept too.
func helper(a, b int) int { return a + b }

// Run uses the heap.
func Run() int {
	h := &items{}
	heap.Init(h)
	return helper(1, 2)
}
`)
	stub, err := Stub(src, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"type item struct{ v int }", "type items []item", "func (h items) Len() int { return len(h) }", "func helper(a, b int) int { return a + b }", "func Run() int {\n\t// TODO: implement\n\treturn 0\n}"} {
		if !strings.Contains(string(stub), want) {
			t.Errorf("stub missing %q:\n%s", want, stub)
		}
	}
	for _, banned := range []string{"secret", "Hidden", "container/heap"} {
		if strings.Contains(string(stub), banned) {
			t.Errorf("stub kept %q:\n%s", banned, stub)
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
	write := func(pkgDir, name string, stub, test []byte) {
		if err := os.MkdirAll(pkgDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(pkgDir, name+".go"), stub, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(pkgDir, name+"_test.go"), test, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for i, k := range All() {
		vs, err := k.Variants()
		if err != nil {
			t.Fatalf("%s: %v", k.ID, err)
		}
		names := []string{""}
		for _, v := range vs {
			names = append(names, v.Name)
		}
		for j, name := range names {
			stub, err := k.Stub(name, (i+j)%2 == 0)
			if err != nil {
				t.Fatalf("%s %s: %v", k.ID, name, err)
			}
			test, err := k.Test(name)
			if err != nil {
				t.Fatalf("%s %s: %v", k.ID, name, err)
			}
			write(filepath.Join(dir, k.Pkg, fmt.Sprintf("v%d", j)), k.Pkg, stub, test)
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

func TestVariants(t *testing.T) {
	k, _ := Find("dp-grid")
	vs, err := k.Variants()
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, v := range vs {
		names = append(names, v.Name)
	}
	if want := []string{"UniquePaths", "MinPathSum", "UniquePathsWithObstacles", "MaximalSquare"}; !slices.Equal(names, want) {
		t.Fatalf("dp-grid variants = %v; want %v", names, want)
	}
	for id, want := range map[string][]string{"bounds": {"LowerBound", "UpperBound"}, "graph-dfs": {"Recursive", "Iterative"}} {
		k, _ := Find(id)
		vs, err := k.Variants()
		if err != nil || len(vs) < 2 || !slices.Equal(vs[0].Funcs, want) {
			t.Errorf("%s first variant = %+v, %v; want funcs %v", id, vs, err, want)
		}
	}
	for _, id := range []string{"trie", "union-find", "lis", "monotonic-deque"} {
		k, _ := Find(id)
		if vs, err := k.Variants(); err != nil || vs != nil {
			t.Errorf("%s variants = %+v, %v; want none", id, vs, err)
		}
	}
	if v, err := k.Variant("minpathsum"); err != nil || v.Name != "MinPathSum" {
		t.Errorf("Variant(minpathsum) = %+v, %v", v, err)
	}
	if _, err := k.Variant("nope"); err == nil || !strings.Contains(err.Error(), "MaximalSquare") {
		t.Errorf("unknown variant error = %v", err)
	}
	trie, _ := Find("trie")
	if _, err := trie.Variant("x"); err == nil || !strings.Contains(err.Error(), "no variants") {
		t.Errorf("variant of trie = %v", err)
	}
}

func TestVariantStubAndTest(t *testing.T) {
	k, _ := Find("dp-grid")
	stub, err := k.Stub("MinPathSum", true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(stub), "func MinPathSum(") || strings.Contains(string(stub), "UniquePaths") {
		t.Errorf("variant stub:\n%s", stub)
	}
	test, err := k.Test("MinPathSum")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(test), "func TestMinPathSum(") || strings.Contains(string(test), "TestMaximalSquare") {
		t.Errorf("variant test:\n%s", test)
	}
	if _, err := k.Stub("nope", true); err == nil {
		t.Error("unknown variant stub accepted")
	}
	if _, err := k.Test("nope"); err == nil {
		t.Error("unknown variant test accepted")
	}
}

func TestFilterTestsDropsUnusedHelpersAndImports(t *testing.T) {
	src := []byte(`package f

import (
	"slices"
	"strings"
	"testing"
)

const null = -1

// helper builds input.
func helper() []int { return []int{null} }

func TestA(t *testing.T) {
	if !slices.Equal(helper(), []int{-1}) {
		t.Fatal("a")
	}
}

func TestB(t *testing.T) {
	if strings.ToUpper("b") != "B" {
		t.Fatal("b")
	}
}
`)
	got, err := FilterTests(src, []string{"TestB"})
	if err != nil {
		t.Fatal(err)
	}
	for _, banned := range []string{"TestA", "helper", "null", "slices"} {
		if strings.Contains(string(got), banned) {
			t.Errorf("filtered test kept %q:\n%s", banned, got)
		}
	}
	got, err = FilterTests(src, []string{"TestA"})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"// helper builds input.", "const null = -1", `"slices"`} {
		if !strings.Contains(string(got), want) {
			t.Errorf("filtered test missing %q:\n%s", want, got)
		}
	}
	if _, err := FilterTests([]byte("nope"), nil); err == nil {
		t.Error("invalid source accepted")
	}
}
