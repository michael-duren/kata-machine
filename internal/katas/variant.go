package katas

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"slices"
	"strings"
)

// Variant is a part of a kata that can be drilled alone: the exported functions some of its tests use, and those tests.
type Variant struct {
	Name  string
	Funcs []string
	Tests []string
}

// Variants groups the kata's tests by the exported functions and method types they use, merging tests that share one.
// It returns nil when every test lands in one group, so the kata only drills whole.
func (k Kata) Variants() ([]Variant, error) {
	src, err := k.Solution()
	if err != nil {
		return nil, err
	}
	test, err := k.Test("")
	if err != nil {
		return nil, err
	}
	return variants(src, test)
}

// Variant returns the variant whose name equals name, ignoring case.
func (k Kata) Variant(name string) (Variant, error) {
	vs, err := k.Variants()
	if err != nil {
		return Variant{}, err
	}
	var names []string
	for _, v := range vs {
		if strings.EqualFold(v.Name, name) {
			return v, nil
		}
		names = append(names, v.Name)
	}
	if len(names) == 0 {
		return Variant{}, fmt.Errorf("kata %s has no variants", k.ID)
	}
	return Variant{}, fmt.Errorf("kata %s has no variant %q; variants: %s", k.ID, name, strings.Join(names, ", "))
}

func variants(src, test []byte) ([]Variant, error) {
	fset := token.NewFileSet()
	sf, err := parser.ParseFile(fset, "", src, parser.SkipObjectResolution)
	if err != nil {
		return nil, fmt.Errorf("parse solution: %w", err)
	}
	tf, err := parser.ParseFile(fset, "", test, parser.SkipObjectResolution)
	if err != nil {
		return nil, fmt.Errorf("parse test: %w", err)
	}
	var order []string
	symbol := map[string]bool{}
	for _, decl := range sf.Decls {
		if d, ok := decl.(*ast.FuncDecl); ok && d.Recv == nil && d.Name.IsExported() {
			order = append(order, d.Name.Name)
			symbol[d.Name.Name] = true
		}
	}
	for name := range receivers(sf) {
		if ast.IsExported(name) {
			symbol[name] = true
		}
	}
	decls := topLevel(tf)
	tests := testNames(tf)
	var groups []Variant
	var used []map[string]bool
	for _, name := range tests {
		syms := map[string]bool{}
		for id := range reachable(decls, []string{name}) {
			if symbol[id] {
				syms[id] = true
			}
		}
		merged := Variant{Tests: []string{name}}
		var rest []Variant
		var restUsed []map[string]bool
		for i, g := range groups {
			if overlaps(used[i], syms) || len(syms) == 0 {
				merged.Tests = append(g.Tests, merged.Tests...)
				for s := range used[i] {
					syms[s] = true
				}
				continue
			}
			rest, restUsed = append(rest, g), append(restUsed, used[i])
		}
		groups, used = append(rest, merged), append(restUsed, syms)
	}
	if len(groups) < 2 {
		return nil, nil
	}
	for i := range groups {
		for _, f := range order {
			if used[i][f] {
				groups[i].Funcs = append(groups[i].Funcs, f)
			}
		}
		names := make([]string, len(groups[i].Tests))
		for j, t := range groups[i].Tests {
			names[j] = strings.TrimPrefix(t, "Test")
		}
		groups[i].Name = strings.Join(names, "+")
	}
	slices.SortStableFunc(groups, func(a, b Variant) int {
		return slices.Index(tests, a.Tests[0]) - slices.Index(tests, b.Tests[0])
	})
	return groups, nil
}

func overlaps(a, b map[string]bool) bool {
	for k := range a {
		if b[k] {
			return true
		}
	}
	return false
}

func testNames(f *ast.File) []string {
	var out []string
	for _, decl := range f.Decls {
		if d, ok := decl.(*ast.FuncDecl); ok && d.Recv == nil && strings.HasPrefix(d.Name.Name, "Test") {
			out = append(out, d.Name.Name)
		}
	}
	return out
}

func topLevel(f *ast.File) map[string]ast.Decl {
	out := map[string]ast.Decl{}
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Recv == nil {
				out[d.Name.Name] = d
			}
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch sp := spec.(type) {
				case *ast.TypeSpec:
					out[sp.Name.Name] = d
				case *ast.ValueSpec:
					for _, n := range sp.Names {
						out[n.Name] = d
					}
				}
			}
		}
	}
	return out
}

func reachable(decls map[string]ast.Decl, roots []string) map[string]bool {
	seen := map[string]bool{}
	queue := slices.Clone(roots)
	for len(queue) > 0 {
		name := queue[0]
		queue = queue[1:]
		if seen[name] {
			continue
		}
		seen[name] = true
		d, ok := decls[name]
		if !ok {
			continue
		}
		ast.Inspect(d, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && !seen[id.Name] {
				queue = append(queue, id.Name)
			}
			return true
		})
	}
	return seen
}

// FilterTests keeps only the named test functions of a test file, plus the declarations and imports they still use.
func FilterTests(src []byte, tests []string) ([]byte, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil, fmt.Errorf("parse test: %w", err)
	}
	text := func(from, to token.Pos) string {
		return string(src[fset.Position(from).Offset:fset.Position(to).Offset])
	}
	decls := topLevel(f)
	live := reachable(decls, tests)
	var kept []ast.Node
	var body strings.Builder
	for _, decl := range f.Decls {
		var doc *ast.CommentGroup
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Recv != nil || !live[d.Name.Name] {
				continue
			}
			doc = d.Doc
		case *ast.GenDecl:
			if d.Tok == token.IMPORT || !genLive(d, live) {
				continue
			}
			doc = d.Doc
		}
		kept = append(kept, decl)
		from := decl.Pos()
		if doc != nil {
			from = doc.Pos()
		}
		body.WriteString(text(from, decl.End()) + "\n\n")
	}
	var out bytes.Buffer
	fmt.Fprintf(&out, "package %s\n\n", f.Name.Name)
	for _, spec := range f.Imports {
		if importUsed(spec, kept) {
			fmt.Fprintf(&out, "import %s\n", text(spec.Pos(), spec.End()))
		}
	}
	out.WriteString("\n" + body.String())
	formatted, err := format.Source(out.Bytes())
	if err != nil {
		return nil, fmt.Errorf("format test: %w", err)
	}
	return formatted, nil
}

func genLive(d *ast.GenDecl, live map[string]bool) bool {
	for _, spec := range d.Specs {
		switch sp := spec.(type) {
		case *ast.TypeSpec:
			if live[sp.Name.Name] {
				return true
			}
		case *ast.ValueSpec:
			for _, n := range sp.Names {
				if live[n.Name] {
					return true
				}
			}
		}
	}
	return false
}
