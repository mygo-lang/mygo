package goast

import (
	"go/ast"
	"go/token"
)

const (
	skipPrelude uint8 = 1 << iota
	skipHelper
)

type DeclAnalysis struct {
	Aliases      []string
	NeedsPrelude bool
}

type analysisFrame struct {
	openedScope bool
	skipPrelude bool
	skipHelper  bool
}

type generatedAnalysis struct {
	defined      map[string]bool
	aliases      []string
	aliasSeen    map[string]bool
	scopes       []map[string]bool
	frames       []analysisFrame
	skipNodes    map[ast.Node]uint8
	needsPrelude bool
}

func AnalyzeGeneratedDecls(decls []ast.Decl, defined map[string]bool) DeclAnalysis {
	analysis := generatedAnalysis{
		defined:   defined,
		aliasSeen: map[string]bool{},
		skipNodes: map[ast.Node]uint8{},
	}
	for _, decl := range decls {
		analysis.walk(decl)
	}
	return DeclAnalysis{Aliases: analysis.aliases, NeedsPrelude: analysis.needsPrelude}
}

func (a *generatedAnalysis) walk(decl ast.Decl) {
	ast.Inspect(decl, func(node ast.Node) bool {
		if node == nil {
			if len(a.frames) > 0 {
				frame := a.frames[len(a.frames)-1]
				a.frames = a.frames[:len(a.frames)-1]
				if frame.openedScope {
					if len(a.scopes) > 0 {
						a.scopes = a.scopes[:len(a.scopes)-1]
					}
				}
			}
			return true
		}
		parentSkipPrelude := false
		parentSkipHelper := false
		if len(a.frames) > 0 {
			parent := a.frames[len(a.frames)-1]
			parentSkipPrelude = parent.skipPrelude
			parentSkipHelper = parent.skipHelper
		}
		flags := a.skipNodes[node]
		frame := analysisFrame{
			skipPrelude: parentSkipPrelude || flags&skipPrelude != 0,
			skipHelper:  parentSkipHelper || flags&skipHelper != 0,
		}
		a.enterNode(node, &frame)
		a.frames = append(a.frames, frame)
		return true
	})
}

func (a *generatedAnalysis) enterNode(node ast.Node, frame *analysisFrame) {
	switch typed := node.(type) {
	case *ast.FuncDecl:
		a.pushScope()
		frame.openedScope = true
		a.declareFields(typed.Recv)
		if typed.Type != nil {
			a.declareFields(typed.Type.Params)
		}
	case *ast.FuncLit:
		a.pushScope()
		frame.openedScope = true
		if typed.Type != nil {
			a.declareFields(typed.Type.Params)
		}
	case *ast.BlockStmt:
		a.pushScope()
		frame.openedScope = true
	case *ast.AssignStmt:
		if typed.Tok == token.DEFINE {
			for _, target := range typed.Lhs {
				a.declareExpr(target)
			}
		}
	case *ast.RangeStmt:
		a.declareExpr(typed.Key)
		a.declareExpr(typed.Value)
	case *ast.GenDecl:
		if typed.Tok == token.VAR || typed.Tok == token.CONST {
			for _, spec := range typed.Specs {
				if value, ok := spec.(*ast.ValueSpec); ok {
					for _, name := range value.Names {
						a.declare(name.Name)
					}
				}
			}
		}
	case *ast.SelectorExpr:
		base := typed.X
		for {
			nested, ok := base.(*ast.SelectorExpr)
			if !ok {
				break
			}
			base = nested.X
		}
		if ident, ok := base.(*ast.Ident); ok && !a.bound(ident.Name) && !a.aliasSeen[ident.Name] {
			a.aliasSeen[ident.Name] = true
			a.aliases = append(a.aliases, ident.Name)
		}
		a.skipNodes[typed.Sel] |= skipPrelude | skipHelper
		if isPreludeHelperName(typed.Sel.Name) {
			a.skipNodes[typed.X] |= skipHelper
		}
	case *ast.Field:
		for _, name := range typed.Names {
			a.skipNodes[name] |= skipPrelude | skipHelper
		}
	case *ast.KeyValueExpr:
		a.skipNodes[typed.Key] |= skipPrelude | skipHelper
	case *ast.Ident:
		if !frame.skipPrelude && preludeNames[typed.Name] {
			a.needsPrelude = true
		}
		if !frame.skipHelper && isPreludeHelperName(typed.Name) {
			if _, defined := a.defined[typed.Name]; !defined {
				a.needsPrelude = true
			}
		}
	}
}

func (a *generatedAnalysis) pushScope() {
	a.scopes = append(a.scopes, map[string]bool{})
}

func (a *generatedAnalysis) declare(name string) {
	if name == "" || name == "_" || len(a.scopes) == 0 {
		return
	}
	a.scopes[len(a.scopes)-1][name] = true
}

func (a *generatedAnalysis) declareFields(fields *ast.FieldList) {
	if fields == nil {
		return
	}
	for _, field := range fields.List {
		for _, name := range field.Names {
			a.declare(name.Name)
		}
	}
}

func (a *generatedAnalysis) declareExpr(expr ast.Expr) {
	if ident, ok := expr.(*ast.Ident); ok {
		a.declare(ident.Name)
	}
}

func (a *generatedAnalysis) bound(name string) bool {
	for index := len(a.scopes) - 1; index >= 0; index-- {
		if a.scopes[index][name] {
			return true
		}
	}
	return false
}
