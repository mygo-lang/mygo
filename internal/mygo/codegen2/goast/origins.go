package goast

import (
	"go/ast"
	"go/token"

	"github.com/mygo-lang/mygo/internal/mygo/ast2"
)

type SourceOrigin struct {
	Span      ast2.SourceSpan
	Category  string
	Precision string
}

type Origins struct {
	marks        map[ast.Node]originMark
	nextSequence uint64
}

type originMark struct {
	origin   SourceOrigin
	sequence uint64
}

type originState struct {
	mark    originMark
	hasMark bool
}

type nodeOrigin struct {
	node   ast.Node
	origin SourceOrigin
	depth  int
}

func NewOrigins() *Origins {
	return &Origins{marks: map[ast.Node]originMark{}}
}

func Mark(origins *Origins, node ast.Node, span ast2.SourceSpan) {
	if origins == nil || node == nil || !ast2.ValidSourcePos(span.Start) {
		return
	}
	if origins.marks == nil {
		origins.marks = map[ast.Node]originMark{}
	}
	if _, exists := origins.marks[node]; exists {
		return
	}
	origins.nextSequence++
	origins.marks[node] = originMark{
		origin:   SourceOrigin{Span: span, Category: "source", Precision: "construct"},
		sequence: origins.nextSequence,
	}
}

// MarkDeclAt is the MyGO FFI face of Mark. MyGO's FFI exposes ast.Decl and
// ast.Node as distinct types, and its ast2 structs are not the Go ast2 structs,
// so the source position is passed as primitive fields.
func MarkDeclAt(origins *Origins, decl ast.Decl, sourceName string, line, column int) {
	position := ast2.SourcePos{SourceName: sourceName, Line: line, Column: column}
	Mark(origins, decl, ast2.SourceSpan{Start: position, End: position})
}

func supportOrigin() SourceOrigin {
	return SourceOrigin{Category: "generated-support", Precision: "support"}
}

func originEqual(left, right SourceOrigin) bool {
	return left.Category == right.Category && left.Precision == right.Precision &&
		left.Span.Start == right.Span.Start && left.Span.End == right.Span.End
}

func isImportDecl(decl ast.Decl) bool {
	d, ok := decl.(*ast.GenDecl)
	return ok && d.Tok == token.IMPORT
}

func inheritOrigin(parent originState, origins *Origins, node ast.Node) originState {
	if origins == nil {
		return parent
	}
	mark, ok := origins.marks[node]
	if !ok {
		return parent
	}
	if !parent.hasMark || mark.sequence < parent.mark.sequence {
		return originState{mark: mark, hasMark: true}
	}
	return parent
}

func collectOriginNodes(origins *Origins, decls []ast.Decl) []nodeOrigin {
	support := supportOrigin()
	stack := make([]originState, 0, 16)
	var out []nodeOrigin
	for _, decl := range decls {
		if isImportDecl(decl) {
			continue
		}
		stack = stack[:0]
		depth := 0
		ast.Inspect(decl, func(node ast.Node) bool {
			if node == nil {
				if len(stack) > 0 {
					stack = stack[:len(stack)-1]
				}
				depth--
				return true
			}
			parent := originState{}
			if len(stack) > 0 {
				parent = stack[len(stack)-1]
			}
			active := inheritOrigin(parent, origins, node)
			stack = append(stack, active)
			origin := support
			if active.hasMark {
				origin = active.mark.origin
			}
			out = append(out, nodeOrigin{node: node, origin: origin, depth: depth})
			depth++
			return true
		})
	}
	return out
}
