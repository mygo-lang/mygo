# Tasks

## 1. Baseline and benchmark fixtures

- [x] 1.1 Use the existing scope-chain benchmark family in
  internal/mygo/typeinference2/benchmark_test.mygo
  (BenchmarkInferBindings{500,2000,8000}Cold, which reuses benchBindingSource with a
  parameter read from every body statement) and record ns/op, B/op, and allocs/op with
  -benchmem; verify it reproduces the 15.7/93/620 ms shape and that the per-binding
  time grows with the binding count
- [x] 1.2 Add a substitution-fold benchmark that runs a single block of increasing
  statement counts, where each statement binds a fresh variable, and record the
  baseline; verify the per-statement fold cost grows with the preceding statement
  count rather than staying flat
- [x] 1.3 Capture a CPU profile of the 8000-binding cold run and of the 500-statement
  fold run and record the share
  attributable to the environment chain walk (envGet, Env.Get, GetBatchOrParent)
  versus the substitution compose (composeSubst, substEntriesInLookupOrder,
  appendSubstEntries); verify both are material contributors before any edit

## 2. Environment lookup memo

- [x] 2.1 Add per-layer ancestor memo maps (Memo and TypeMemo) to Env in types.mygo,
  sharing them across prepends of one local batch and starting fresh maps when a batch
  seals or a new layer is built; verify go build ./... and the existing typeinference2
  suite pass and that a layer only caches results after its own local batch misses
- [x] 2.2 Change GetBatchOrParent and envSelfTypedSchemeParent to check the local
  Entry/Batch first and then resolve the Parent chain through the layer memo, so a name
  bound at the base resolves without walking every intermediate layer; verify envGet
  and envGetTypeScheme match the recursive oracle on a chained fixture
- [x] 2.3 Add a shadowing and precedence fixture where an inner binding shadows an
  outer name of the same kind and a type and value share a name, plus a
  type-versus-value fixture; verify lookup resolves the nearer binding and the
  type-level path is distinct from the value-level path, matching the current compiler
- [x] 2.4 Add a sibling-isolation test that infers two branches from one shared
  ancestor Env, lets one branch populate the shared memo, and checks both results;
  verify the second branch sees no entries the first added and the shared memo stays
  pure across the ancestor chain
- [x] 2.5 Re-run the scope-chain benchmark and record the new shape; verify the
  per-binding time stays roughly constant from 500 to 8000 bindings and allocations
  do not rise above the linear baseline

## 3. Substitution block accumulator

- [x] 3.1 Thread an owned substAccumulator (Entries, first-occurrence Index, MaxID)
  through inferBlockItems and inferTypedBlockItems, appending each statement's
  lookup-order bindings and materializing one flat Subst at block exit; verify substGet
  resolves each variable to the same type, in the same lookup priority, as repeated
  composeSubst flattening on overlap and fallback-layer fixtures
- [x] 3.2 Keep composeSubst's flatten path and empty-side short circuit intact so the
  shared-DAG protection documented for examples/parsec/json stays in place; verify the
  parsec tests and examples/parsec/json build and inference do not regress
- [x] 3.3 Add compose equivalence fixtures for the empty side, a single shared
  identifier between the two sides, and a chain of three folds; verify substGet
  returns the older-wins binding in each case and an empty side leaves the other
  substitution's bindings unchanged
- [x] 3.4 Re-run the substitution-fold benchmark and a generalization fixture with
  scheme quantification; verify the per-statement fold cost stays proportional to the
  statements that actually bind and the generalized types are unchanged

## 4. Integration validation

- [x] 4.1 Regenerate every zz_*.gen.go with go run ./cmd/mygo --bootstrap sync .,
  rebuild the CLI, and sync the repository twice; verify the second generation is
  byte-identical and git diff lists only the intended source and generated files
- [x] 4.2 Run the parser2, typeinference2, codegen3, and compiler suites and
  go build ./...; verify all pass, with the codegen3 module tests run under
  GOPROXY=off where the sandbox blocks the default proxy
- [x] 4.3 Run the differential corpus and LSP tests and compare inferred types,
  predicates, diagnostics, and generated Go against the pre-change compiler; verify
  they are byte-identical so the observable results are unchanged
- [x] 4.4 Compare final benchmarks against the 1.x baseline and record the achieved
  speedup, allocation change, and any remaining superlinear shape in the change
  summary; verify the scope-chain and substitution-fold curves are both proportional

## Results (this machine, -benchtime=1x -benchmem, medians of 3 runs)

### Scope-chain lookups (BenchmarkInferBindings*Cold)

| Workload | Before | After |
|---|---:|---:|
| InferBindings500Cold | 16.2 ms / 3.77 MB / 23,285 allocs | 12.6 ms / 3.77 MB / 23,528 allocs |
| InferBindings2000Cold | 88.6 ms / 14.81 MB / 90,050 allocs | 48.8 ms / 14.80 MB / 90,857 allocs |
| InferBindings8000Cold | 493.7 ms / 59.06 MB / 357,057 allocs | 150.6 ms / 59.01 MB / 360,120 allocs |

Per-binding time went from 32.4, 44.3, and 61.7 us (growing with the binding count)
to 25.1, 24.4, and 18.8 us (flat). The 8000-binding run is 3.3x faster. Allocation
count stays within 1% of the linear baseline.

### Statement substitution fold (BenchmarkInferSubstFold*Cold)

| Workload | Before | After |
|---|---:|---:|
| InferSubstFold500Cold | 315.5 ms / 87.47 MB / 578,253 allocs | 37.2 ms / 6.52 MB / 79,641 allocs |
| InferSubstFold2000Cold | 4,401 ms / 1,450.76 MB / 8,467,384 allocs | 143.3 ms / 25.97 MB / 318,002 allocs |
| InferSubstFold8000Cold | not measured (quadratic, roughly 70 s projected) | 405.4 ms / 104.12 MB / 1,271,371 allocs |

The 2000-statement run is 30.7x faster and uses 55.9x fewer bytes. Per-statement
time after the change is 74.4, 71.6, and 50.7 us, flat across the three sizes. The
pre-change 8000 run was not measured because its quadratic growth would have
required roughly 70 s and 23 GB.

### Declaration spot check

InferDecls2000Cold moved from 353.8 ms / 472,837 allocs to a final 243.8 ms /
502,881 allocs (single-run timings on this host vary). InferDecls8000Cold measured
723.9 ms / 263.2 MB / 2,007,783 allocs, with allocations scaling linearly. The
allocation increase comes from the two small memo maps created per sealed Env layer.

## Integration verification

- Full repository bootstrap sync with `go run ./cmd/mygo --bootstrap sync .`, CLI
  rebuild, and a second sync with the rebuilt CLI produced byte-identical generated
  files (aggregate md5 e1a099898347ea41dfbe70203da4b5f8 on both passes). Only
  typeinference2 sources and their generated files changed in git.
- parser2 full suite passes (including TestDifferentialCorpusMatchesLegacyParser,
  133 s). typeinference2 passes with the new env and fold fixtures. LSP suite passes
  (147 s).
- codegen3 suite passes under GOPROXY=off. compiler suite passes under GOPROXY=off
  (596 s, including the codegen3 differential tests). ast2, common2, formatter,
  metadata, optimizer3, and codegen2 suites pass. `go build ./...` passes.
- The pre-change recursive walk is retained as an oracle in
  TestEnvMemoMatchesRecursiveOracle, and accumulated block substitutions are compared
  with repeated composeSubst flattening in the new fold tests.
