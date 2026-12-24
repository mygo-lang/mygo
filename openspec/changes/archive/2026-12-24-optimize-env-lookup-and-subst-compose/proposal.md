# Proposal

## Why

The 2026-10-30 and 2026-12-24 optimizations removed the import-environment
rebuild, the per-declaration free-variable recomputation, and the predeclaration
scope walk. Two quadratic paths remain on the expression-inference hot loop, and
both show up in the binding-heavy benchmark. On this machine, inferring one
function with 8000 sequential `let` bindings takes 620 ms against 15.7 ms for 500
bindings, which is 16 times the work for 40 times the time, while allocations
stay linear at about 44 per binding. Time grows and allocations do not, so the
cost is repeated scanning rather than copying. The two scans are the runtime
environment name lookup and the per-statement substitution compose.

## What Changes

- Resolve a name during expression inference in time proportional to the number
  of lexical layers actually consulted, instead of walking a parent chain whose
  length grows with the number of bindings already added to the same scope. Each
  `let v = a + i` looks up the parameter `a` from the base of the chain, so an
  N-binding body currently costs O(N^2) probes.
- Compose the running substitution once per statement without materializing the
  whole ordered entry list on every call. `inferBlockItems` folds each statement
  result into an accumulator through `composeSubst`, and the current flatten path
  copies the accumulated entries each time, giving O(N^2) for an N-statement block.
- Keep the existing newest-first precedence, shadowing, substitution ordering, and
  free-variable behavior unchanged, and keep generated Go byte-identical.
- Add benchmarks that separate the name-lookup cost from the substitution-compose
  cost, and record before and after time, bytes, and allocations.

Out of scope: the Hindley-Milner unification rules and occurs check, the canonical
value representation tracked by the codegen3 representation tasks, incremental
parsing, LSP caching, the per-binding allocation constant, and the wide `ast2.Expr`
size that makes a codegen3-built front end slower than a codegen2-built one.

## Capabilities

### New Capabilities

None. The affected capability already exists and already requires linear scaling
for inference work. This change adds requirements that pin down the two paths fixed
here.

### Modified Capabilities

- `inference-stage-performance`: add requirements that a name lookup during
  expression inference does not walk a chain that grows with earlier bindings in
  the same scope, and that folding statement substitutions stays proportional to
  the statement count rather than copying the accumulated entries per statement.

## Impact

- internal/mygo/typeinference2/types.mygo (`Env.Get`, `GetBatchOrParent`, local
  batch sealing and the parent `Ref[Env]` chain)
- internal/mygo/typeinference2/env.mygo (`envGet`, `envSelfTypedScheme` chain walk)
- internal/mygo/typeinference2/unify.mygo (`composeSubst`, `substEntriesInLookupOrder`,
  `appendSubstEntries`, `substGet` fallback resolution)
- internal/mygo/typeinference2/infer.mygo (`inferBlockItems` and `inferBlockStep`
  substitution accumulation)
- New or extended MyGO benchmarks under internal/mygo/typeinference2
- Regenerated `zz_*.gen.go` files through the bootstrap pipeline after each edit
- Gated by the differential corpus test, the byte-identical and fixed-point sync
  checks, and `go build ./...` plus `go test ./...`
