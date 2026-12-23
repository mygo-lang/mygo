# Tasks

## 1. Generate workspace dependencies before importers

- [x] 1.1 Make bootstrap sync generate an imported MyGO package whose sources are available in the workspace before inferring its importer (`internal/mygo/compiler/bootstrap.mygo`), leaving Prelude inference-only and metadata-only dependencies untouched. Verify with a clean temporary module whose `cmd/app` directory sorts before its `impl` provider package: `mygo sync .` succeeds.
- [x] 1.2 Deduplicate and sort the sync written-file accumulator so a dependency generated during an import walk is reported once while `CompileDirBootstrap` keeps returning its transitive list. Verify with compiler tests asserting unique sorted paths from both entry points.
- [x] 1.3 Make `mygo build ./cmd/app` and a subdirectory `mygo sync <dir>` generate imported workspace dependencies before inference. Verify with clean-checkout compiler and CLI regression tests that generated Go exists for the dependencies and the build succeeds; update stage-timing expectations affected by dependency-first generation.
- [x] 1.4 Regenerate checked-in `.gen.go` outputs affected by the bootstrap changes and verify `go test ./internal/mygo/compiler` passes; record any pre-existing `cmd/mygo` failures separately.

## 2. Carry package metadata in build state

- [x] 2.1 Add per-package metadata storage to `BootstrapState`, populate it from codegen2 package completion, codegen3 package completion, and verified codegen3 cache hits, and make `bootstrapCollectMyGoPkgInfos` prefer the stored record with the source-directory metadata read as fallback. Verify with compiler tests that a dependency compiled under another output root supplies metadata to its importer and that a metadata file on disk still serves a precompiled dependency.
- [x] 2.2 Add a cold codegen3 sync regression for a clean multi-package module whose importer dynamically boxes a dependency type with one matching implementation while the provider directory sorts after the importer. Verify the sync succeeds and the importer's generated Go in the cache calls the dynamic constructor; codegen3 Go emission for cross-package dynamic dispatch is outside this change.
- [x] 2.3 Populate the metadata record from the verified codegen3 cache entry on a hit without writing beside `.mygo` sources. Verify the repository-clean test confirms dependency metadata came from the cache and no metadata file appeared in the source tree.
- [x] 2.4 Regenerate checked-in generated files affected by the codegen changes and verify the cache and metadata compiler tests pass.

## 3. Metadata impl declarations for imported packages

- [x] 3.1 Extend `metadata.PackageMetadata` with importer-facing impl records covering inherent, named interface, and anonymous default impls, including type parameters, target, optional interface, and method signatures with their `using` constraints, and bump `SchemaVersion`. Verify metadata validation rejects the previous schema with the dependency diagnostic and unit tests round-trip each impl form.
- [x] 3.2 Emit the impl records from codegen2 metadata generation for generic and constrained impls with deterministic ordering. Verify codegen2 metadata tests assert records for representative inherent and typeclass impls while dynamic `implementations` output stays unchanged.
- [x] 3.3 Reconstruct `ImplDecl` declarations in `metadata.ExportedDecls()` with placeholder bodies, the existing type and constraint conversion, and stable ordering. Verify type-inference tests resolve imported typeclass methods (for example `Slice.Len` through `IEnumerable`) and inherent methods (for example `lib.Widget.New`) from metadata-only package information.
- [x] 3.4 Cover warm codegen3 runs where a cached dependency is consumed by a re-inferred importer. Verify a two-run integration test that changes only the importer resolves the imported typeclass and inherent methods and produces the same generated Go as a cold run.
- [x] 3.5 Update embedded metadata fixtures and tests to the new schema version and update `docs/compiler/dynamic-typeclass-values.md` and `docs/compiler3/cache.md` to state that metadata carries recovered impl declarations and that schema changes reject stale artifacts. Verify the documented fields match the emitted metadata and the tests pass.

## 4. Dynamic boxing diagnostics

- [x] 4.1 Return a failure reason from dynamic boxing resolution and thread it through explicit `as` conversions and expected-dynamic-type inference so no-candidate, ambiguous-candidate, and missing-or-incompatible-metadata failures are distinct. Verify type-inference tests assert the new diagnostic text for each case and existing boxing tests still pass.
- [x] 4.2 Ensure the unique-implementation case with invalid or missing metadata names the producer dependency and the required constructor metadata or ABI/schema instead of reporting no unique compatible implementation. Verify with an inference test and an end-to-end compile using incompatible metadata.

## 5. Integration verification

- [x] 5.1 Add an end-to-end compiler regression matching the reported scenario: `cmd/app` imports a listener package that imports a backend package declaring one `impl Backend[BackendType]`, with `value as backends.Backend` inside a conditional expression. Verify clean `mygo build` succeeds and dispatches to the selected implementation, and cold and warm `mygo --codegen3 sync` succeed for the same project.
- [x] 5.2 Run the affected suites with writable caches and record the commands and results in the task notes: `go test ./internal/mygo/metadata ./internal/mygo/typeinference2 ./internal/mygo/codegen2 ./internal/mygo/codegen3 ./internal/mygo/compiler ./cmd/mygo`. Verify the codegen3 repository-clean and cache tests pass.
- [x] 5.3 Record the fix in `HISTORY.md` and update any `KNOWN_ISSUES.md` entry the change resolves. Verify the recorded statements match the commands and results from 5.2.

## Verification

- `openspec validate "fix-bootstrap-dependency-metadata" --strict` passed.
- `go test ./internal/mygo/metadata ./internal/mygo/typeinference2 ./internal/mygo/codegen2 ./internal/mygo/codegen3 -count=1` passed.
- `go test ./internal/mygo/compiler -count=1 -timeout=15m` passed in 535s.
- Targeted dependency metadata regression run (7 tests in `internal/mygo/compiler`, including cold and warm codegen3 sync, metadata-only impl resolution, incompatible metadata rejection, and import-cycle diagnostics) passed in 53s.
- `go test ./cmd/mygo -count=1` ran in 55s; `TestPipelineBuildGeneratesWorkspaceDependencies` passed. The only failure is the pre-existing `TestPipelineIR3Scaffolding`, which also fails on unmodified HEAD (`3ac6dedf`) because codegen3 stages the replaced MyGO module inside `.mygo-cache` below the test root and `mygoDirs` then discovers those staged `.mygo` files.
- Regenerated checked-in generated outputs with the new compiler (`mygo sync .`); the 21 `zz_mygo_metadata.gen.go` files now declare `schemaVersion` 2 and include importer-facing `impls`.
- codegen3 Go emission for cross-package dynamic boxing and dispatch remains a pre-existing gap outside this change: `--codegen3 build` on such a program still reports undefined `NewMygoDynamic...`/dispatch wrappers. The codegen3 checks here cover inference, packaging, and generated declaration output through `--codegen3 sync` and dependency metadata recovery.
