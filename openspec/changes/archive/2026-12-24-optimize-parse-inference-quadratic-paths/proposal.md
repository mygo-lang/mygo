# Proposal

## Why

The 2026-10-30 optimizations removed the import-environment and free-variable
recomputation costs, but both stages still contain quadratic paths that the
earlier changes listed as non-goals. On this machine a single block holding
8000 statements takes about 25 s to parse, and inferring one file with 8000
declarations takes about 8.7 s and allocates 1.3 GB, with time growing faster
than the declaration count. Profiling traces these to a few concrete assembly
and lookup patterns, each with a local fix that keeps the current observable
output.

## What Changes

- Assemble typed declaration positions in one index-bounded pass instead of a
  recursive Prepend. This removes the largest allocation source in the
  inference benchmark, about 57% of allocated bytes.
- Replace the List round-trip in joinCstElements with direct slice
  concatenation, and restructure the statement, expression-run, and top-level
  declaration grouping loops to extend an owned accumulator. Flat blocks then
  parse in time proportional to their element count.
- Deduplicate declaration names with a map index instead of a linear Fold scan
  per name.
- Build the predeclaration environment as a single indexed batch so signature
  resolution and declared-entry extraction resolve each name in constant time
  instead of walking a scope chain that grows with the declaration count.
- Slice lexer token text from the source at emit time instead of concatenating
  one byte per step, so a long string or comment token costs its length once.
- Add benchmarks for flat statement blocks and long-token lexing, and record
  before and after time, bytes, and allocations for the affected workloads.

Out of scope: the Hindley-Milner algorithm and unification rules, the persistent
local Env used during expression inference, incremental parsing, LSP caching,
and the lexer's per-token enum boxing and slice growth, which are constant-factor
allocation rather than superlinear cost.

## Capabilities

### New Capabilities

None. Both affected capabilities already exist and already require linear
scaling. This change adds requirements that pin down the specific paths fixed
here.

### Modified Capabilities

- parse-stage-performance: add requirements that flat statement and declaration
  sequences assemble in linear time, and that lexing a token does not accumulate
  its text one byte at a time.
- inference-stage-performance: add requirements that typed declaration positions
  assemble linearly, that predeclaration name lookup is constant per name, and
  that declaration-name deduplication does not rescan the accumulated names.

## Impact

- internal/mygo/typeinference2/diagnostic.mygo (typedDeclarationPositions)
- internal/mygo/typeinference2/types.mygo (sourceDeclNames, appendUniqueName,
  predeclaration environment assembly)
- internal/mygo/typeinference2/infer.mygo and env.mygo (predeclareFunctionsWithState,
  Env batch construction)
- internal/mygo/parser2/syntax_cst_builders.mygo (joinCstElements,
  functionBodyStatementsFrom, syntaxTypeRunsFrom, groupTopLevelDeclarations)
- internal/mygo/parser2/syntax_lexer.mygo (token text accumulation)
- New or extended MyGO benchmarks under internal/mygo/parser2 and
  internal/mygo/typeinference2
- Regenerated zz_*.gen.go files through the bootstrap pipeline after each edit
- Gated by the differential corpus test, lossless and formatter idempotence
  tests, a full sync plus go build ./..., and a byte-identical fixed-point check
