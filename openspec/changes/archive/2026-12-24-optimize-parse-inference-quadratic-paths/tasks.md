# Tasks

## 1. Baseline and benchmark fixtures

- [x] 1.1 Add a flat-statement-block benchmark (2000, 4000, 8000 statements in one
  block) to internal/mygo/parser2/benchmark_test.mygo and record baseline ns/op,
  B/op, and allocs/op; verify it runs and the per-statement cost grows with size
- [x] 1.2 Add a long-token lexing benchmark (a multi-kilobyte string literal and
  comment) and record baseline; verify it runs and reports allocations
- [x] 1.3 Record the inference baseline for InferDecls2000Cold and
  InferDecls8000Cold with -benchmem and a memprofile; verify
  typedDeclarationPositions is the largest alloc_space contributor

## 2. Typed declaration positions

- [x] 2.1 Rewrite typedDeclarationPositions in diagnostic.mygo as an
  index-bounded accumulator that appends non-import positions in source order;
  verify a unit test asserts the order, values, and import filtering match the
  current output
- [x] 2.2 Add a regression fixture mixing import, value, and type declarations and
  verify the produced positions and generated Go are unchanged
- [x] 2.3 Re-run the InferDecls benchmarks and a memprofile and record the
  allocation reduction; verify typedDeclarationPositions no longer dominates
  alloc_space and the 8000-declaration cost stays proportional

## 3. Declaration-name deduplication

- [x] 3.1 Thread a seen-name map through sourceDeclNames, appendUniqueName, and the
  enum/impl helpers in types.mygo, appending a name only when non-empty and absent;
  verify a unit test covers first-occurrence order and empty-name skipping
- [x] 3.2 Add a many-distinct-names fixture and verify name collection is
  proportional to the declaration count; verify the duplicate and empty-name
  behavior test passes

## 4. Predeclaration indexed batch

- [x] 4.1 Add a growing-batch predeclaration path to predeclareFunctionsWithState
  (one fresh batch per pass, Append entries, Set the index newest-wins, union
  FreeVars, reverse Entries at finalize); verify go build ./... and the existing
  predeclaration tests pass
- [x] 4.2 Add shadowing, duplicate-name, and type-versus-value fixtures plus a
  sibling-branch isolation test; verify lookup precedence and ToSlice order match
  the pre-change compiler
- [x] 4.3 Verify declaredEnvEntries reads the shallow environment and the
  single-file 8000-declaration predeclaration stays proportional; record before
  and after time
- [x] 4.4 Run the typeinference2 suite and the differential corpus; verify inferred
  types, predicates, and diagnostics are unchanged

## 5. CST concatenation and grouping

- [x] 5.1 Replace the List round-trip in joinCstElements with fresh slice
  concatenation in syntax_cst_builders.mygo; verify a concatenation order/bytes
  unit test and the lossless tests pass
- [x] 5.2 Restructure functionBodyStatementsFrom and syntaxTypeRunsFrom to extend an
  owned accumulator by appending run elements; verify the flat-block benchmark is
  proportional and the lossless and formatter idempotence tests pass
- [x] 5.3 Restructure groupTopLevelDeclarations into a left-fold with an owned
  accumulator; verify the many-declaration grouping benchmark is proportional and
  the grouped CST matches the current tree
- [x] 5.4 Add an aliasing regression test that appends into a grouped result and
  checks the source elements are untouched; verify it passes

## 6. Lexer token text

- [x] 6.1 Drop the per-byte raw parameter from the scanners and slice
  input[start.Offset : state.Offset] at emit in syntax_lexer.mygo; verify token
  text, kind, and span equality across the corpus and that the long-token
  benchmark is proportional to token length
- [x] 6.2 Regenerate and verify the lexer trampoline symbol is present, the
  flat-file stack regression passes, and malformed-source diagnostics are
  unchanged

## 7. Integration validation

- [x] 7.1 Regenerate all zz_*.gen.go, rebuild the CLI, and sync the repository
  twice; verify the second generation is byte-identical and git diff shows only
  intended files
- [x] 7.2 Run the parser2, typeinference2, and compiler suites and go build ./...;
  verify all pass
- [x] 7.3 Compare final benchmarks against the 1.x baseline and report the achieved
  speedup, allocation reduction, and remaining hotspots in the change summary

## Inference results (this machine, -benchtime=1x -benchmem)

| Workload | Before | After |
|---|---:|---:|
| InferDecls2000Cold | 800 ms / 132 MB | 314 ms / 64 MB |
| InferDecls8000Cold | 8.67 s / 1.31 GB | 1.92 s / 268 MB |
| InferBindings8000Cold | 602 ms / 59 MB | 609 ms / 59 MB |

The 2000 to 8000 declaration time ratio fell from 10.8x to 6.1x, and allocated
bytes now grow about 4.2x for 4x declarations (near linear). The memprofile no
longer lists typedDeclarationPositions among the top allocation sources (it was
57.6% of allocated bytes). New fixtures TestTypedDeclarationPositionsOrderAndFiltering,
TestSourceDeclNamesDedup, TestPredeclareShadowingAndOrder, and
TestPredeclareSiblingIsolation pass, and the full typeinference2 suite passes.

Remaining hotspot: the residual mild superlinearity now sits in inferDeclsAtInto,
the expression-inference loop whose persistent local Env was a declared non-goal
of this change. Predeclaration itself is no longer a dominant cost. A follow-up
change can address the main-loop local Env if a fresh profile shows it material.

## Parse results (this machine, -benchtime=1x -benchmem)

| Workload | Before | After |
|---|---:|---:|
| LexSourceDecls8000 | 408 ms / 189 MB / 677k allocs | 420 ms / 189 MB / 536k allocs |
| ParseSyntaxDecls8000 | 1068 ms / 408 MB / 6.7M allocs | 853 ms / 350 MB / 3.7M allocs |
| ParseFileDecls8000 | 1270 ms / 439 MB / 7.0M allocs | 1088 ms / 381 MB / 4.0M allocs |
| ParseFileReal16x | 330 ms / 69 MB | 278 ms / 60 MB |
| FlatStatements8000 (one block) | 23.85 s / 9.7 GB / 260M allocs | 0.657 s / 225 MB / 2.4M allocs |
| LongToken64K lexing | 3.45 s / 4.4 GB / 128k allocs | 3.6 ms / 6.9 KB / 43 allocs |

The flat-block per-statement cost went from 1.21/2.00/2.98 ms (quadratic) to
114/95/82 us (linear). Long-token lexing now scales linearly with constant
allocations. The declaration-heavy parse stage, already near-linear after the
prior change, drops 14-20% in time and 43-45% in allocations.

## Integration verification

- parser2 full suite passes (198 tests), including the differential corpus gate,
  all lossless/formatter tests, and malformed-source diagnostics. A frozen
  346-file corpus plus 16 edge fixtures produced byte-identical lexed-element,
  diagnostic, and recursive-CST dumps before and after (2,874,421 lines).
- typeinference2 full suite passes, plus the four new regression fixtures.
- compiler full suite passes (598 s). The codegen3 tests build temporary Go
  modules and hang under this sandbox's restricted network with the default
  GOPROXY; they pass with GOPROXY=off (TestImplAndMethodValueCodegen3 6.75 s).
  This is an environment limitation, not a regression from this change.
- go build ./... passes.
- Fixed point: a whole-repo sync, CLI rebuild, and second whole-repo sync
  produced byte-identical generated Go (aggregate zz md5 2c36f7a18a73c7b7b3d7088621acbed5
  on both passes).
