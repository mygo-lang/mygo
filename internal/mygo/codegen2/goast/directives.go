package goast

import (
	"fmt"
	"go/ast"
	"path/filepath"
	"strings"

	"github.com/mygo-lang/mygo/internal/mygo/ast2"
)

type LineDirectiveOutput struct {
	Source  string
	Failure string
}

type directiveInsertion struct {
	offset int
	text   string
}

func directiveName(name, fallback string) string {
	if strings.TrimSpace(name) == "" {
		name = fallback
	}
	name = strings.ReplaceAll(strings.ReplaceAll(name, "\n", "_"), "\r", "_")
	name = strings.ReplaceAll(name, "*/", "_")
	if strings.HasPrefix(name, "<") {
		return name
	}
	return filepath.Base(name)
}

func directiveText(origin SourceOrigin, line, column int, sourceName, generatedName string) string {
	position := origin.Span.Start
	name := directiveName(position.SourceName, sourceName)
	if origin.Category != "source" || !ast2.ValidSourcePos(position) {
		position = ast2.SourcePos{SourceName: generatedName, Line: line, Column: column}
		name = directiveName(generatedName, generatedName)
	}
	return fmt.Sprintf(" /*line %s:%d:%d*/", name, position.Line, position.Column)
}

func directiveInsertions(
	lineStarts []int,
	lineOrigins []SourceOrigin,
	sourceName, generatedName string,
) []directiveInsertion {
	var out []directiveInsertion
	var last SourceOrigin
	hasLast := false
	for index, offset := range lineStarts {
		origin := lineOrigins[index]
		if hasLast && originEqual(last, origin) {
			continue
		}
		out = append(out, directiveInsertion{
			offset: offset,
			text:   directiveText(origin, index+1, 1, sourceName, generatedName),
		})
		last = origin
		hasLast = true
	}
	return out
}

func ApplyLineDirectives(origins *Origins, source string, decls []ast.Decl, sourceName, generatedName string) LineDirectiveOutput {
	ranges, err := generatedRanges(origins, source, decls)
	if err != nil {
		return LineDirectiveOutput{Failure: err.Error()}
	}
	return applyLineDirectiveRanges(source, ranges, sourceName, generatedName)
}

func applyLineDirectiveRanges(
	source string,
	ranges []GeneratedRange,
	sourceName, generatedName string,
) LineDirectiveOutput {
	lineStarts := []int{0}
	for index, value := range []byte(source) {
		if value == '\n' && index+1 < len(source) {
			lineStarts = append(lineStarts, index+1)
		}
	}
	lineOrigins := lineOriginsFromRanges(ranges, lineStarts, len(source))
	entries := directiveInsertions(lineStarts, lineOrigins, sourceName, generatedName)
	var builder strings.Builder
	previous := 0
	for _, entry := range entries {
		if entry.offset < previous || entry.offset > len(source) {
			return LineDirectiveOutput{Failure: "invalid line-directive insertion boundary"}
		}
		builder.WriteString(source[previous:entry.offset])
		builder.WriteString(entry.text)
		previous = entry.offset
	}
	builder.WriteString(source[previous:])
	return LineDirectiveOutput{Source: builder.String()}
}

func lineOriginsFromRanges(
	ranges []GeneratedRange,
	lineStarts []int,
	sourceLen int,
) []SourceOrigin {
	support := supportOrigin()
	lineOrigins := make([]SourceOrigin, len(lineStarts))
	lineFirst := make([]int, len(lineStarts))
	lineKnown := make([]bool, len(lineStarts))
	for index := range lineOrigins {
		lineOrigins[index] = support
		lineFirst[index] = sourceLen + 1
	}
	// Ranges follow rendered AST preorder, so their start offsets are non-decreasing.
	line := 0
	for _, item := range ranges {
		if item.Start < 0 || item.Start >= sourceLen {
			continue
		}
		for line+1 < len(lineStarts) && lineStarts[line+1] <= item.Start {
			line++
		}
		if !lineKnown[line] || item.Start < lineFirst[line] ||
			(item.Start == lineFirst[line] && item.Origin.Category == "source" && lineOrigins[line].Category != "source") {
			lineOrigins[line] = item.Origin
			lineFirst[line] = item.Start
			lineKnown[line] = true
		}
	}
	return lineOrigins
}
