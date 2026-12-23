package goast

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"reflect"
	"strings"
)

type OriginNode struct {
	Node  ast.Node
	Key   string
	Start int
	End   int
}

type GeneratedRange struct {
	Start  int
	End    int
	Origin SourceOrigin
}

type renderedNode struct {
	node  ast.Node
	start int
	end   int
	depth int
}

type alignedPair struct {
	generated int
	rendered  int
	depth     int
	tainted   bool
}

func structuralKey(v reflect.Value, cache map[ast.Node]string) string {
	if !v.IsValid() {
		return "nil"
	}
	if v.Type() == reflect.TypeOf(token.NoPos) {
		return ""
	}
	switch v.Kind() {
	case reflect.Interface, reflect.Pointer:
		if v.IsNil() {
			return "nil"
		}
		if node, ok := v.Interface().(ast.Node); ok {
			if cached, found := cache[node]; found {
				return cached
			}
			inner := v
			for inner.Kind() == reflect.Interface || inner.Kind() == reflect.Pointer {
				inner = inner.Elem()
			}
			result := fmt.Sprintf("%T:%x", node, sha256.Sum256([]byte(structuralKey(inner, cache))))
			cache[node] = result
			return result
		}
		return structuralKey(v.Elem(), cache)
	case reflect.Struct:
		result := v.Type().String()
		for i := 0; i < v.NumField(); i++ {
			name := v.Type().Field(i).Name
			if name == "Obj" || name == "Scope" || name == "Doc" || name == "Comment" || name == "Comments" {
				continue
			}
			result += "|" + name + ":" + structuralKey(v.Field(i), cache)
		}
		return result
	case reflect.Slice:
		var out strings.Builder
		out.WriteByte('[')
		for i := 0; i < v.Len(); i++ {
			out.WriteString(structuralKey(v.Index(i), cache))
			out.WriteByte(';')
		}
		out.WriteByte(']')
		return out.String()
	default:
		return fmt.Sprint(v.Interface())
	}
}

func collectRenderedNodes(source string) ([]renderedNode, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "generated.go", source, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	var out []renderedNode
	for _, decl := range file.Decls {
		if isImportDecl(decl) {
			continue
		}
		depth := 0
		ast.Inspect(decl, func(node ast.Node) bool {
			if node == nil {
				depth--
				return true
			}
			out = append(out, renderedNode{
				node:  node,
				start: fset.Position(node.Pos()).Offset,
				end:   fset.Position(node.End()).Offset,
				depth: depth,
			})
			depth++
			return true
		})
	}
	return out, nil
}

func sameNodeShape(left, right ast.Node) bool {
	if left == nil || right == nil {
		return left == right
	}
	switch l := left.(type) {
	case *ast.Ident:
		r, ok := right.(*ast.Ident)
		return ok && l.Name == r.Name
	case *ast.BasicLit:
		r, ok := right.(*ast.BasicLit)
		return ok && l.Kind == r.Kind && l.Value == r.Value
	case *ast.CompositeLit:
		r, ok := right.(*ast.CompositeLit)
		return ok && l.Incomplete == r.Incomplete
	case *ast.SliceExpr:
		r, ok := right.(*ast.SliceExpr)
		return ok && l.Slice3 == r.Slice3
	case *ast.UnaryExpr:
		r, ok := right.(*ast.UnaryExpr)
		return ok && l.Op == r.Op
	case *ast.BinaryExpr:
		r, ok := right.(*ast.BinaryExpr)
		return ok && l.Op == r.Op
	case *ast.StructType:
		r, ok := right.(*ast.StructType)
		return ok && l.Incomplete == r.Incomplete
	case *ast.InterfaceType:
		r, ok := right.(*ast.InterfaceType)
		return ok && l.Incomplete == r.Incomplete
	case *ast.ChanType:
		r, ok := right.(*ast.ChanType)
		return ok && l.Dir == r.Dir
	case *ast.EmptyStmt:
		r, ok := right.(*ast.EmptyStmt)
		return ok && l.Implicit == r.Implicit
	case *ast.IncDecStmt:
		r, ok := right.(*ast.IncDecStmt)
		return ok && l.Tok == r.Tok
	case *ast.AssignStmt:
		r, ok := right.(*ast.AssignStmt)
		return ok && l.Tok == r.Tok
	case *ast.BranchStmt:
		r, ok := right.(*ast.BranchStmt)
		return ok && l.Tok == r.Tok
	case *ast.RangeStmt:
		r, ok := right.(*ast.RangeStmt)
		return ok && l.Tok == r.Tok
	case *ast.GenDecl:
		r, ok := right.(*ast.GenDecl)
		return ok && l.Tok == r.Tok
	case *ast.Comment:
		r, ok := right.(*ast.Comment)
		return ok && l.Text == r.Text
	default:
		return reflect.TypeOf(left) == reflect.TypeOf(right)
	}
}

func generatedRanges(origins *Origins, source string, decls []ast.Decl) ([]GeneratedRange, error) {
	generated := collectOriginNodes(origins, decls)
	rendered, err := collectRenderedNodes(source)
	if err != nil {
		return nil, err
	}
	if ranges, ok := directRanges(generated, rendered, len(source)); ok {
		return ranges, nil
	}
	return fallbackRanges(generated, rendered, len(source)), nil
}

func directRanges(generated []nodeOrigin, rendered []renderedNode, sourceLen int) ([]GeneratedRange, bool) {
	pairs, ok := alignNodes(generated, rendered)
	if !ok {
		return nil, false
	}
	ranges := make([]GeneratedRange, 0, len(pairs)+1)
	ranges = append(ranges, GeneratedRange{Start: 0, End: sourceLen, Origin: supportOrigin()})
	for _, pair := range pairs {
		if pair.tainted {
			continue
		}
		candidate := generated[pair.generated]
		line := rendered[pair.rendered]
		ranges = append(ranges, GeneratedRange{Start: line.start, End: line.end, Origin: candidate.origin})
	}
	return ranges, true
}

func alignNodes(generated []nodeOrigin, rendered []renderedNode) ([]alignedPair, bool) {
	pairs := make([]alignedPair, 0, len(rendered))
	ancestors := make([]int, 0, 16)
	generatedIndex := 0
	renderedIndex := 0
	for generatedIndex < len(generated) && renderedIndex < len(rendered) {
		candidate := generated[generatedIndex]
		line := rendered[renderedIndex]
		if sameEntry(candidate, line) {
			ancestors = popAncestors(ancestors, pairs, candidate.depth)
			pairs = append(pairs, alignedPair{generated: generatedIndex, rendered: renderedIndex, depth: candidate.depth})
			ancestors = append(ancestors, len(pairs)-1)
			generatedIndex++
			renderedIndex++
			continue
		}
		if isSkippableNode(candidate.node) && generatedIndex+1 < len(generated) && sameEntry(generated[generatedIndex+1], line) {
			ancestors = taintAncestors(ancestors, pairs, candidate.depth)
			generatedIndex++
			continue
		}
		if isSkippableNode(line.node) && renderedIndex+1 < len(rendered) && sameEntry(candidate, rendered[renderedIndex+1]) {
			ancestors = taintAncestors(ancestors, pairs, line.depth)
			renderedIndex++
			continue
		}
		return nil, false
	}
	for generatedIndex < len(generated) {
		candidate := generated[generatedIndex]
		if !isSkippableNode(candidate.node) {
			return nil, false
		}
		ancestors = taintAncestors(ancestors, pairs, candidate.depth)
		generatedIndex++
	}
	for renderedIndex < len(rendered) {
		line := rendered[renderedIndex]
		if !isSkippableNode(line.node) {
			return nil, false
		}
		ancestors = taintAncestors(ancestors, pairs, line.depth)
		renderedIndex++
	}
	return pairs, true
}

func popAncestors(ancestors []int, pairs []alignedPair, depth int) []int {
	for len(ancestors) > 0 && pairs[ancestors[len(ancestors)-1]].depth >= depth {
		ancestors = ancestors[:len(ancestors)-1]
	}
	return ancestors
}

func taintAncestors(ancestors []int, pairs []alignedPair, depth int) []int {
	ancestors = popAncestors(ancestors, pairs, depth)
	for _, index := range ancestors {
		pairs[index].tainted = true
	}
	return ancestors
}

func sameEntry(generated nodeOrigin, rendered renderedNode) bool {
	return generated.depth == rendered.depth && sameNodeShape(generated.node, rendered.node)
}

func isSkippableNode(node ast.Node) bool {
	switch typed := node.(type) {
	case *ast.FieldList:
		return len(typed.List) == 0
	case *ast.EmptyStmt:
		return true
	}
	return false
}

func fallbackRanges(generated []nodeOrigin, rendered []renderedNode, sourceLen int) []GeneratedRange {
	support := supportOrigin()
	queues := map[string][]SourceOrigin{}
	generatedCache := map[ast.Node]string{}
	for _, item := range generated {
		key := structuralKey(reflect.ValueOf(item.node), generatedCache)
		queues[key] = append(queues[key], item.origin)
	}
	renderedCache := map[ast.Node]string{}
	consumed := map[string]int{}
	ranges := make([]GeneratedRange, 0, len(rendered)+1)
	ranges = append(ranges, GeneratedRange{Start: 0, End: sourceLen, Origin: support})
	for _, item := range rendered {
		key := structuralKey(reflect.ValueOf(item.node), renderedCache)
		queue := queues[key]
		offset := consumed[key]
		if offset >= len(queue) {
			continue
		}
		ranges = append(ranges, GeneratedRange{Start: item.start, End: item.end, Origin: queue[offset]})
		consumed[key] = offset + 1
	}
	return ranges
}
