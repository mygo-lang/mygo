# Tasks

## 1. Baseline and benchmark fixtures

- [ ] 1.1 Add a scope-chain benchmark in internal/mygo/typeinference2/benchmark_test.mygo
  that reuses benchBindingSource (a parameter read from every body statement) at
  500, 2000, and 8000 bindings and records ns/op, B/op, and allocs/op with
  -benchmem; verify it reproduces the 15.7/93/620 ms shape and that the per-binding
  time grows with the binding count
- [ ] 1.2 Add a substitution-fold benchmark that runs a single block of increasing
  statement counts, where each statement binds a fresh variable, and record the
  baseline; verify the per-statement fold cost grows with the preceding statement
  count rather than staying flat
- [ ] 1.3 Capture a CPU profile of the 8000-binding cold run and record the share
  attributable to the environment chain walk (envGet, Env.Get, GetBatchOrParent)
  versus the substitution compose (composeSubst, substEntriesInLookupOrder,
  appendSubstEntries); verify both are material contributors before any edit

## 2. Environment flattened scope index

- [ ] 2.1 Add a lazily built flattened name index to the Env layer in types.mygo,
  populated on first Get miss by walking the sealed ancestor batches in newest-first
  order and inserting first-occurrence-wins into a fresh map stored behind an Option
  written once; verify go build ./... and the existing typeinference2 suite pass and
  that the index stays empty until a miss fills it
- [ ] 2.2 Change Env.Get and GetBatchOrParent to probe the flattened index after a
  local-batch miss and before recursing through Parent, so a name bound at the base
  resolves without walking every intermediate layer; verify envGet and
  envGetTypeScheme in env.mygo return the same scheme as the pre-change recursive walk
  on a chained fixture
- [ ] 2.3 Add a shadowing and precedence fixture where an inner binding shadows an
  outer name of the same kind and a type and value share a name, plus a
  type-versus-value fixture; verify lookup resolves the nearer binding and the
  type-level path is distinct from the value-level path, matching the current compiler
- [ ] 2.4 Add a sibling-isolation test that infers two branches from one shared
  ancestor Env, lets only one branch trigger the flattened index, and checks both
  results; verify the second branch sees no entries the first added and the index is
  never mutated after another layer reads it
- [ ] 2.5 Re-run the scope-chain benchmark and record the new shape; verify the
  per-binding time stays roughly constant from 500 to 8000 bindings and allocations
  do not rise above the linear baseline

## 3. Substitution fallback fold

- [ ] 3.1 Keep the empty-side short circuit in composeSubst and replace the
  non-empty flatten with a fold that links the newer and older substitutions as
  Fallbacks layers, reusing substPrepend/substAppend; verify substGet resolves each
  variable to the same type, in the same lookup priority, as the flatten path on a
  two-substitution overlap fixture
- [ ] 3.2 Bound the fallback walk so repeated composition does not reopen the shared
  DAG cost that the current comment warns about; add path-local dedup (a visited set)
  to substGetFallbacks and cap the fallback depth the same way the local batch caps
  layer width; verify the examples/parsec/json inference stays linear and does not
  regress against the pre-change compose
- [ ] 3.3 Add compose equivalence fixtures for the empty side, a single shared
  identifier between the two sides, and a chain of three folds; verify substGet
  returns the newest-wins binding in each case and an empty side returns the other
  substitution without copying its entries
- [ ] 3.4 Re-run the substitution-fold benchmark and a generalization fixture with
  scheme quantification; verify the per-statement fold cost stays proportional to the
  statements that actually bind and the generalized types are unchanged

## 4. Integration validation

- [ ] 4.1 Regenerate every zz_*.gen.go with go run ./cmd/mygo --bootstrap sync .,
  rebuild the CLI, and sync the repository twice; verify the second generation is
  byte-identical and git diff lists only the intended source and generated files
- [ ] 4.2 Run the parser2, typeinference2, codegen3, and compiler suites and
  go build ./...; verify all pass, with the codegen3 module tests run under
  GOPROXY=off where the sandbox blocks the default proxy
- [ ] 4.3 Run the differential corpus and LSP tests and compare inferred types,
  predicates, diagnostics, and generated Go against the pre-change compiler; verify
  they are byte-identical so the observable results are unchanged
- [ ] 4.4 Compare final benchmarks against the 1.x baseline and record the achieved
  speedup, allocation change, and any remaining superlinear shape in the change
  summary; verify the scope-chain and substitution-fold curves are both proportional
