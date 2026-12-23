# Tasks

## 1. Baselines and benchmark coverage

- [x] 1.1 Add a `BenchmarkCodegen3JoinHeavy` emission benchmark covering nested joins, guarded switches, jumps, and hoisted locals, with a test that verifies generated output parity, then regenerate its checked-in test file and verify `go test ./internal/mygo/codegen3 -run '^$' -bench '^BenchmarkCodegen3JoinHeavy$' -benchmem -benchtime=1x` passes
- [x] 1.2 Record pre-change codegen3 file-scaling results for 1, 4, 16, and 64 files and the codegen2 `BenchmarkApplyLineDirectives` result, including Go version, cache state, time, allocations, and output parity checks, then verify the baseline file contains every requested field
- [x] 1.3 Capture byte snapshots of generated Go for representative multi-file codegen2 and codegen3 fixtures, including source and support line directives and repeated declarations, then verify each snapshot matches current output and can be diffed after later steps

## 2. Shared provenance fast path

- [x] 2.1 Change `goast.Origins` to store explicit marks with sequence numbers and compute effective origins by ancestor inheritance while preserving the exported API and first-mark-wins behavior, then verify ancestor and descendant mark-order tests and existing provenance tests pass
- [x] 2.2 Add direct preorder pairing between generated declarations and the reparsed source tree with node and scalar checks, use `parser.SkipObjectResolution` for the reparsed tree, and keep structural matching as the fallback, then verify tests for repeated nodes, inserted wrapper nodes, and byte-snapshot parity pass
- [x] 2.3 Build line origins from ordered node ranges and ordered line starts without `queues`, `consumed`, directive maps, or a final sort, then verify codegen2 and codegen3 provenance tests pass, snapshot diffs are empty, and both benchmarks improve
- [x] 2.4 Split the `goast` provenance implementation into cohesive files for origin marks, range matching, and directive insertion while preserving exported names, then verify `go test ./internal/mygo/codegen2/goast ./internal/mygo/codegen2 ./internal/mygo/codegen3` passes
- [x] 2.5 Record post-change codegen2 and codegen3 provenance benchmark results in `docs/compiler3/performance.md` with workload, toolchain, cache state, time, allocations, and parity evidence, then verify the documented commands reproduce the measurements

## 3. Codegen3 package emission context

- [x] 3.1 Extend `PackageEmissionContext` with precomputed canonical package and alias sets, compact enum set, Go import paths, helper name set, and package flags, and add `impl` query methods while keeping ordered output in slices, then verify focused tests for canonical lookup, helper ownership, aliases, and prelude detection pass
- [x] 3.2 Reuse the prepared context in `generateFileWithContext` and `setCanonicalPackages` so per-file emission does not rebuild package-wide alias and import data, then verify `TestCodegen3EmissionContextMatchesSingleFileEntry` and multi-file import and alias tests pass
- [x] 3.3 Combine generated-Go alias and prelude helper analysis into one walk that accepts precomputed helper names, keep the existing single-purpose functions as wrappers, then verify codegen2 and codegen3 import and prelude tests pass and the emission benchmark shows reduced allocations
- [x] 3.4 Update the codegen3 emission documentation if the package context or import analysis description changes, then verify the documented tests and commands still match the code

## 4. Codegen3 join analysis

- [x] 4.1 Introduce `JoinFacts` with `impl` accumulation helpers and a `Set` for label deduplication while preserving ordered hoists and targets, then verify duplicate label, hoist order, and target parameter tests pass
- [x] 4.2 Replace separate presence and collection scans with a light scan for join and self-tail presence plus one combined join analysis when needed, then verify `BenchmarkCodegen3JoinHeavy` parity and nested join, guard, jump, and hoist tests pass
- [x] 4.3 Remove single-purpose scans that no longer have callers while keeping missing hoist type diagnostics intact, then verify the codegen3 and codegen2 package suites pass

## 5. Codegen3 module organization

- [x] 5.1 Split `join.mygo`, `codegen3.mygo`, `match.mygo`, and `boundary.mygo` into cohesive files by responsibility as described in `design.md`, regenerate their checked-in generated files, and remove obsolete generated files, then verify `go test ./internal/mygo/codegen3` passes
- [x] 5.2 Split `codegen3_test.mygo` along the same feature boundaries when it remains oversized, regenerate its checked-in test file, then verify every existing codegen3 test still runs under the same test name
- [x] 5.3 Check that no stale `zz_*.gen.go` or `zz_*.gen_test.go` files remain for removed source files, then verify repository-clean and no-generated-source checks pass

## 6. Integration verification and performance report

- [x] 6.1 Run the codegen2 provenance, codegen2 package, codegen3 package, differential behavior, repository-clean, and byte-parity checks in an environment with module dependencies available, then verify all listed suites pass
- [x] 6.2 Re-run the codegen2 provenance benchmark, codegen3 file-scaling benchmark at 1, 4, 16, and 64 files, and `BenchmarkCodegen3JoinHeavy` on the same toolchain, then verify results are comparable with the baseline and all output parity checks pass
- [x] 6.3 Update `docs/compiler3/performance.md` with before-and-after tables for both backends, workload and declaration counts, toolchain, cache state, elapsed time, allocations, output parity, and the module-cache limitation for compiler benchmarks, then verify every reported command is reproducible or the limitation is stated
