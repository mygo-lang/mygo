# Tasks

## 1. Baseline and benchmark fixtures

- [ ] 1.1 Add a flat-statement-block benchmark (2000, 4000, 8000 statements in one
  block) to internal/mygo/parser2/benchmark_test.mygo and record baseline ns/op,
  B/op, and allocs/op; verify it runs and the per-statement cost grows with size
- [ ] 1.2 Add a long-token lexing benchmark (a multi-kilobyte string literal and
  comment) and record baseline; verify it runs and reports allocations
- [ ] 1.3 Record the inference baseline for InferDecls2000Cold and
  InferDecls8000Cold with -benchmem and a memprofile; verify
  typedDeclarationPositions is the largest alloc_space contributor

## 2. Typed declaration positions

- [ ] 2.1 Rewrite typedDeclarationPositions in diagnostic.mygo as an
  index-bounded accumulator that appends non-import positions in source order;
  verify a unit test asserts the order, values, and import filtering match the
  current output
- [ ] 2.2 Add a regression fixture mixing import, value, and type declarations and
  verify the produced positions and generated Go are unchanged
- [ ] 2.3 Re-run the InferDecls benchmarks and a memprofile and record the
  allocation reduction; verify typedDeclarationPositions no longer dominates
  alloc_space and the 8000-declaration cost stays proportional

## 3. Declaration-name deduplication

- [ ] 3.1 Thread a seen-name map through sourceDeclNames, appendUniqueName, and the
  enum/impl helpers in types.mygo, appending a name only when non-empty and absent;
  verify a unit test covers first-occurrence order and empty-name skipping
- [ ] 3.2 Add a many-distinct-names fixture and verify name collection is
  proportional to the declaration count; verify the duplicate and empty-name
  behavior test passes

## 4. Predeclaration indexed batch

- [ ] 4.1 Add a growing-batch predeclaration path to predeclareFunctionsWithState
  (one fresh batch per pass, Append entries, Set the index newest-wins, union
  FreeVars, reverse Entries at finalize); verify go build ./... and the existing
  predeclaration tests pass
- [ ] 4.2 Add shadowing, duplicate-name, and type-versus-value fixtures plus a
  sibling-branch isolation test; verify lookup precedence and ToSlice order match
  the pre-change compiler
- [ ] 4.3 Verify declaredEnvEntries reads the shallow environment and the
  single-file 8000-declaration predeclaration stays proportional; record before
  and after time
- [ ] 4.4 Run the typeinference2 suite and the differential corpus; verify inferred
  types, predicates, and diagnostics are unchanged

## 5. CST concatenation and grouping

- [ ] 5.1 Replace the List round-trip in joinCstElements with fresh slice
  concatenation in syntax_cst_builders.mygo; verify a concatenation order/bytes
  unit test and the lossless tests pass
- [ ] 5.2 Restructure functionBodyStatementsFrom and syntaxTypeRunsFrom to extend an
  owned accumulator by appending run elements; verify the flat-block benchmark is
  proportional and the lossless and formatter idempotence tests pass
- [ ] 5.3 Restructure groupTopLevelDeclarations into a left-fold with an owned
  accumulator; verify the many-declaration grouping benchmark is proportional and
  the grouped CST matches the current tree
- [ ] 5.4 Add an aliasing regression test that appends into a grouped result and
  checks the source elements are untouched; verify it passes

## 6. Lexer token text

- [ ] 6.1 Drop the per-byte raw parameter from the scanners and slice
  input[start.Offset : state.Offset] at emit in syntax_lexer.mygo; verify token
  text, kind, and span equality across the corpus and that the long-token
  benchmark is proportional to token length
- [ ] 6.2 Regenerate and verify the lexer trampoline symbol is present, the
  flat-file stack regression passes, and malformed-source diagnostics are
  unchanged

## 7. Integration validation

- [ ] 7.1 Regenerate all zz_*.gen.go, rebuild the CLI, and sync the repository
  twice; verify the second generation is byte-identical and git diff shows only
  intended files
- [ ] 7.2 Run the parser2, typeinference2, and compiler suites and go build ./...;
  verify all pass
- [ ] 7.3 Compare final benchmarks against the 1.x baseline and report the achieved
  speedup, allocation reduction, and remaining hotspots in the change summary
