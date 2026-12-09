package katas

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"path"
	"slices"
	"strconv"
	"strings"
)

const todo = "\t// TODO: implement\n"

// Stub turns reference source into a practice skeleton: exported signatures and docs stay, bodies return zero values.
// Types with methods become empty structs; unexported code goes unless documented "Provided:"; only limits top-level funcs.
func Stub(src []byte, hints bool, only ...string) ([]byte, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil, fmt.Errorf("parse solution: %w", err)
	}
	s := stubber{fset: fset, src: src, receivers: receivers(f), provided: provided(f), hints: hints, only: only}
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			s.funcDecl(d)
		case *ast.GenDecl:
			s.genDecl(d)
		}
	}
	var out bytes.Buffer
	if f.Doc != nil {
		out.WriteString(s.text(f.Doc.Pos(), f.Doc.End()) + "\n")
	}
	fmt.Fprintf(&out, "package %s\n\n", f.Name.Name)
	body := s.body.String()
	for _, spec := range f.Imports {
		if importUsed(spec, s.kept) {
			fmt.Fprintf(&out, "import %s\n", s.text(spec.Pos(), spec.End()))
		}
	}
	out.WriteString("\n" + body)
	formatted, err := format.Source(out.Bytes())
	if err != nil {
		return nil, fmt.Errorf("format stub: %w", err)
	}
	return formatted, nil
}

type stubber struct {
	fset      *token.FileSet
	src       []byte
	receivers map[string]bool
	provided  map[string]bool
	hints     bool
	only      []string
	kept      []ast.Node
	body      strings.Builder
}

func (s *stubber) text(from, to token.Pos) string {
	return string(s.src[s.fset.Position(from).Offset:s.fset.Position(to).Offset])
}

func (s *stubber) doc(groups ...*ast.CommentGroup) {
	for _, g := range groups {
		if g != nil {
			text := s.text(g.Pos(), g.End())
			if !s.hints {
				text = stripHints(text)
			}
			s.body.WriteString(text + "\n")
			return
		}
	}
}

func (s *stubber) funcDecl(d *ast.FuncDecl) {
	if isProvided(d.Doc) || (d.Recv != nil && s.provided[recvName(d.Recv).Name]) {
		s.kept = append(s.kept, d)
		s.verbatim(d.Doc, d.Pos(), d.End())
		return
	}
	if !d.Name.IsExported() || d.Body == nil {
		return
	}
	if d.Recv != nil && !recvName(d.Recv).IsExported() {
		return
	}
	if d.Recv == nil && len(s.only) > 0 && !slices.Contains(s.only, d.Name.Name) {
		return
	}
	s.kept = append(s.kept, d.Type)
	if d.Recv != nil {
		s.kept = append(s.kept, d.Recv)
	}
	s.doc(d.Doc)
	s.body.WriteString(s.text(d.Pos(), d.Body.Lbrace) + "{\n" + todo + s.zeroReturn(d.Type.Results) + "}\n\n")
}

func (s *stubber) genDecl(d *ast.GenDecl) {
	if d.Tok == token.IMPORT {
		return
	}
	single := len(d.Specs) == 1
	for _, spec := range d.Specs {
		switch sp := spec.(type) {
		case *ast.TypeSpec:
			if s.provided[sp.Name.Name] {
				s.kept = append(s.kept, sp)
				s.doc(sp.Doc, groupDoc(d, single))
				s.body.WriteString("type " + s.text(sp.Pos(), sp.End()) + "\n\n")
				continue
			}
			if !sp.Name.IsExported() {
				continue
			}
			s.doc(sp.Doc, groupDoc(d, single))
			if s.receivers[sp.Name.Name] {
				s.body.WriteString("type " + sp.Name.Name + " struct{}\n\n")
				continue
			}
			s.kept = append(s.kept, sp)
			s.body.WriteString("type " + s.text(sp.Pos(), sp.End()) + "\n\n")
		case *ast.ValueSpec:
			if !anyExported(sp.Names) {
				continue
			}
			s.kept = append(s.kept, sp)
			s.doc(sp.Doc, groupDoc(d, single))
			s.body.WriteString(d.Tok.String() + " " + s.text(sp.Pos(), sp.End()) + "\n\n")
		}
	}
}

func groupDoc(d *ast.GenDecl, single bool) *ast.CommentGroup {
	if single {
		return d.Doc
	}
	return nil
}

func anyExported(names []*ast.Ident) bool {
	for _, n := range names {
		if n.IsExported() {
			return true
		}
	}
	return false
}

func receivers(f *ast.File) map[string]bool {
	out := map[string]bool{}
	for _, decl := range f.Decls {
		if d, ok := decl.(*ast.FuncDecl); ok && d.Recv != nil {
			out[recvName(d.Recv).Name] = true
		}
	}
	return out
}

func recvName(list *ast.FieldList) *ast.Ident {
	expr := list.List[0].Type
	for {
		switch t := expr.(type) {
		case *ast.StarExpr:
			expr = t.X
		case *ast.IndexExpr:
			expr = t.X
		case *ast.IndexListExpr:
			expr = t.X
		case *ast.Ident:
			return t
		default:
			return ast.NewIdent("_")
		}
	}
}

func importUsed(spec *ast.ImportSpec, nodes []ast.Node) bool {
	p, err := strconv.Unquote(spec.Path.Value)
	if err != nil {
		return false
	}
	name := path.Base(p)
	if spec.Name != nil {
		name = spec.Name.Name
	}
	used := false
	for _, n := range nodes {
		ast.Inspect(n, func(node ast.Node) bool {
			if sel, ok := node.(*ast.SelectorExpr); ok {
				if id, ok := sel.X.(*ast.Ident); ok && id.Name == name {
					used = true
				}
			}
			return !used
		})
	}
	return used
}

func (s *stubber) zeroReturn(results *ast.FieldList) string {
	if results == nil || len(results.List) == 0 {
		return ""
	}
	if len(results.List[0].Names) > 0 {
		return "\treturn\n"
	}
	zeros := make([]string, len(results.List))
	for i, field := range results.List {
		zeros[i] = zeroValue(s.text(field.Type.Pos(), field.Type.End()))
	}
	return "\treturn " + strings.Join(zeros, ", ") + "\n"
}

func zeroValue(typ string) string {
	switch typ {
	case "bool":
		return "false"
	case "string":
		return `""`
	case "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64",
		"float32", "float64", "byte", "rune", "uintptr":
		return "0"
	case "any", "error":
		return "nil"
	}
	for _, prefix := range []string{"*", "[]", "map[", "func", "chan", "<-chan", "interface"} {
		if strings.HasPrefix(typ, prefix) {
			return "nil"
		}
	}
	return typ + "{}"
}

func stripHints(doc string) string {
	lines := strings.Split(doc, "\n")
	kept := lines[:0]
	for _, line := range lines {
		i := strings.Index(line, "Template:")
		if i < 0 {
			kept = append(kept, line)
			continue
		}
		if rest := strings.TrimSpace(strings.TrimPrefix(line[:i], "//")); rest != "" {
			kept = append(kept, strings.TrimRight(line[:i], " "))
		}
	}
	return strings.Join(kept, "\n")
}

const providedMarker = "Provided:"

func isProvided(g *ast.CommentGroup) bool {
	return g != nil && strings.Contains(g.Text(), providedMarker)
}

func provided(f *ast.File) map[string]bool {
	out := map[string]bool{}
	for _, decl := range f.Decls {
		d, ok := decl.(*ast.GenDecl)
		if !ok || d.Tok != token.TYPE {
			continue
		}
		for _, spec := range d.Specs {
			sp := spec.(*ast.TypeSpec)
			if isProvided(sp.Doc) || (len(d.Specs) == 1 && isProvided(d.Doc)) {
				out[sp.Name.Name] = true
			}
		}
	}
	return out
}

func (s *stubber) verbatim(doc *ast.CommentGroup, from, to token.Pos) {
	s.doc(doc)
	s.body.WriteString(s.text(from, to) + "\n\n")
}
