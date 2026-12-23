package goast

import (
	"go/ast"
	"strings"
	"testing"

	"github.com/mygo-lang/mygo/internal/mygo/ast2"
)

func provenanceTestDecl(name string) ast.Decl {
	return MustFuncDeclFromParts(name, nil, nil, nil, "", "println(1)", false)
}

func TestDirectProvenanceMatchesStructuralFallback(t *testing.T) {
	first := provenanceTestDecl("same")
	second := provenanceTestDecl("same")
	origins := NewOrigins()
	MarkDeclAt(origins, first, "source.mygo", 10, 2)
	MarkDeclAt(origins, second, "source.mygo", 20, 2)
	source, err := RenderWithLegacy("sample", nil, []ast.Decl{first, second}, nil)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	generated := collectOriginNodes(origins, []ast.Decl{first, second})
	rendered, err := collectRenderedNodes(source)
	if err != nil {
		t.Fatalf("collect rendered: %v", err)
	}
	direct, ok := directRanges(generated, rendered, len(source))
	if !ok {
		t.Fatal("direct pairing rejected matching trees")
	}
	fallback := fallbackRanges(generated, rendered, len(source))
	if len(direct) != len(fallback) {
		t.Fatalf("range count differs: direct %d, fallback %d", len(direct), len(fallback))
	}
	for index := range direct {
		left := direct[index]
		right := fallback[index]
		if left.Start != right.Start || left.End != right.End {
			t.Fatalf("range %d bounds differ: direct %+v, fallback %+v", index, left, right)
		}
	}
	directOutput := applyLineDirectiveRanges(source, direct, "source.mygo", "generated.go")
	fallbackOutput := applyLineDirectiveRanges(source, fallback, "source.mygo", "generated.go")
	if directOutput.Failure != "" || fallbackOutput.Failure != "" || directOutput.Source != fallbackOutput.Source {
		t.Fatalf("direct and fallback directives differ:\ndirect: %s\nfallback: %s", directOutput.Failure, fallbackOutput.Failure)
	}
}

func TestDirectProvenanceHandlesEmptyResultFieldList(t *testing.T) {
	statements := []ast.Stmt{&ast.EmptyStmt{}, &ast.ReturnStmt{}}
	first := MustFuncDeclFromStmtsMulti("value_1", nil, nil, nil, nil, statements, false)
	second := MustFuncDeclFromStmtsMulti("value_2", nil, nil, nil, nil, statements, false)
	decls := []ast.Decl{first, second}
	origins := NewOrigins()
	MarkDeclAt(origins, first, "sample.mygo", 10, 1)
	MarkDeclAt(origins, second, "sample.mygo", 20, 1)
	source, err := RenderWithLegacy("sample", nil, decls, nil)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	generated := collectOriginNodes(origins, decls)
	rendered, err := collectRenderedNodes(source)
	if err != nil {
		t.Fatalf("collect rendered: %v", err)
	}
	direct, ok := directRanges(generated, rendered, len(source))
	if !ok {
		t.Fatalf("direct pairing rejected generated function:\n%s", source)
	}
	fallback := fallbackRanges(generated, rendered, len(source))
	directOutput := applyLineDirectiveRanges(source, direct, "sample.mygo", "generated.go")
	fallbackOutput := applyLineDirectiveRanges(source, fallback, "sample.mygo", "generated.go")
	if directOutput.Failure != "" || fallbackOutput.Failure != "" || directOutput.Source != fallbackOutput.Source {
		t.Fatalf("direct and fallback directives differ:\n%s\n%s", directOutput.Failure, fallbackOutput.Failure)
	}
}

func TestProvenanceMarksPreserveFirstMarkOrder(t *testing.T) {
	decl := provenanceTestDecl("run").(*ast.FuncDecl)
	statement := decl.Body.List[0]

	t.Run("ancestor then descendant", func(t *testing.T) {
		origins := NewOrigins()
		MarkDeclAt(origins, decl, "source.mygo", 10, 1)
		Mark(origins, statement, provenanceSpan("source.mygo", 20, 1))
		result := applyProvenance(t, origins, decl)
		if !strings.Contains(result, "/*line source.mygo:10:1*/") {
			t.Fatalf("ancestor origin missing:\n%s", result)
		}
		if strings.Contains(result, "/*line source.mygo:20:1*/") {
			t.Fatalf("later descendant origin replaced ancestor origin:\n%s", result)
		}
	})

	t.Run("descendant then ancestor", func(t *testing.T) {
		origins := NewOrigins()
		Mark(origins, statement, provenanceSpan("source.mygo", 20, 1))
		MarkDeclAt(origins, decl, "source.mygo", 10, 1)
		result := applyProvenance(t, origins, decl)
		if !strings.Contains(result, "/*line source.mygo:10:1*/") ||
			!strings.Contains(result, "/*line source.mygo:20:1*/") {
			t.Fatalf("nested mark origins missing:\n%s", result)
		}
	})

	t.Run("same node marked twice", func(t *testing.T) {
		origins := NewOrigins()
		MarkDeclAt(origins, decl, "source.mygo", 10, 1)
		MarkDeclAt(origins, decl, "source.mygo", 30, 1)
		result := applyProvenance(t, origins, decl)
		if !strings.Contains(result, "/*line source.mygo:10:1*/") ||
			strings.Contains(result, "/*line source.mygo:30:1*/") {
			t.Fatalf("repeated mark changed the first origin:\n%s", result)
		}
	})
}

func TestProvenanceRepeatedNodesKeepSeparateOrigins(t *testing.T) {
	first := provenanceTestDecl("same")
	second := provenanceTestDecl("same")
	origins := NewOrigins()
	MarkDeclAt(origins, first, "source.mygo", 10, 2)
	MarkDeclAt(origins, second, "source.mygo", 20, 2)
	source, err := RenderWithLegacy("sample", nil, []ast.Decl{first, second}, nil)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	result := ApplyLineDirectives(origins, source, []ast.Decl{first, second}, "source.mygo", "generated.go")
	if result.Failure != "" {
		t.Fatalf("line directives: %s", result.Failure)
	}
	if !strings.Contains(result.Source, "/*line source.mygo:10:2*/") ||
		!strings.Contains(result.Source, "/*line source.mygo:20:2*/") {
		t.Fatalf("repeated nodes lost separate origins:\n%s", result.Source)
	}
}

func TestProvenanceFallsBackForInsertedWrapper(t *testing.T) {
	call := &ast.CallExpr{
		Fun:  &ast.StarExpr{X: &ast.Ident{Name: "T"}},
		Args: []ast.Expr{&ast.Ident{Name: "x"}},
	}
	decl := &ast.FuncDecl{
		Name: ast.NewIdent("run"),
		Type: &ast.FuncType{Params: &ast.FieldList{}},
		Body: &ast.BlockStmt{List: []ast.Stmt{&ast.ReturnStmt{Results: []ast.Expr{call}}}},
	}
	origins := NewOrigins()
	MarkDeclAt(origins, decl, "source.mygo", 10, 1)
	source, err := RenderWithLegacy("sample", nil, []ast.Decl{decl}, nil)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	generated := collectOriginNodes(origins, []ast.Decl{decl})
	rendered, err := collectRenderedNodes(source)
	if err != nil {
		t.Fatalf("collect rendered: %v", err)
	}
	if _, ok := directRanges(generated, rendered, len(source)); ok {
		t.Fatalf("direct pairing accepted a wrapper mismatch:\n%s", source)
	}
	result := ApplyLineDirectives(origins, source, []ast.Decl{decl}, "source.mygo", "generated.go")
	if result.Failure != "" {
		t.Fatalf("line directives: %s", result.Failure)
	}
	if !strings.Contains(result.Source, "/*line source.mygo:10:1*/") {
		t.Fatalf("fallback lost the source origin:\n%s", result.Source)
	}
}

func applyProvenance(t *testing.T, origins *Origins, decl ast.Decl) string {
	t.Helper()
	source, err := RenderWithLegacy("sample", nil, []ast.Decl{decl}, nil)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	result := ApplyLineDirectives(origins, source, []ast.Decl{decl}, "source.mygo", "generated.go")
	if result.Failure != "" {
		t.Fatalf("line directives: %s", result.Failure)
	}
	return result.Source
}

func provenanceSpan(sourceName string, line, column int) ast2.SourceSpan {
	position := ast2.SourcePos{SourceName: sourceName, Line: line, Column: column}
	return ast2.SourceSpan{Start: position, End: position}
}
