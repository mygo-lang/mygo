# Tasks

## 1. Generate workspace dependencies before importers

- [ ] 1.1 Make bootstrap sync generate an imported MyGO package whose sources are available in the workspace before inferring its importer (`internal/mygo/compiler/bootstrap.mygo`), leaving Prelude inference-only and metadata-only dependencies untouched. Verify with a clean temporary module whose `cmd/app` directory sorts before its `impl` provider package: `mygo sync .` succeeds.
- [ ] 1.2 Deduplicate and sort the sync written-file accumulator so a dependency generated during an import walk is reported once while `CompileDirBootstrap` keeps returning its transitive list. Verify with compiler tests asserting unique sorted paths from both entry points.
- [ ] 1.3 Make `mygo build ./cmd/app` and a subdirectory `mygo sync <dir>` generate imported workspace dependencies before inference. Verify with clean-checkout compiler and CLI regression tests that generated Go exists for the dependencies and the build succeeds; update stage-timing expectations affected by dependency-first generation.
- [ ] 1.4 Regenerate checked-in `.gen.go` outputs affected by the bootstrap changes and verify `go test ./internal/mygo/compiler ./cmd/mygo` passes.

## 2. Carry package metadata in build state

- [ ] 2.1 Add per-package metadata storage to `BootstrapState`, populate it from codegen2 package completion, codegen3 package completion, and verified codegen3 cache hits, and make `bootstrapCollectMyGoPkgInfos` prefer the stored record with the source-directory metadata read as fallback. Verify with compiler tests that a dependency compiled under another output root supplies metadata to its importer and that a metadata file on disk still serves a precompiled dependency.
- [ ] 2.2 Add a cold `--codegen3 build` regression for a clean multi-package module whose importer dynamically boxes a dependency type with one matching implementation while the provider directory sorts after the importer. Verify the build succeeds and the importer's generated Go calls the dynamic constructor.
- [ ] 2.3 Populate the metadata record from the verified codegen3 cache entry on a hit without writing beside `.mygo` sources. Verify the repository-clean test confirms dependency metadata came from the cache and no metadata file appeared in the source tree.
- [ ] 2.4 Regenerate checked-in generated files affected by the codegen changes and verify the cache and metadata compiler tests pass.

## 3. Metadata impl declarations for imported packages

- [ ] 3.1 Extend `metadata.PackageMetadata` with importer-facing impl records covering inherent, named interface, and anonymous default impls, including type parameters, target, optional interface, constraints, and method signatures, and bump `SchemaVersion`. Verify metadata validation rejects the previous schema with the dependency diagnostic and unit tests round-trip each impl form.
- [ ] 3.2 Emit the impl records from codegen2 metadata generation for generic and constrained impls with deterministic ordering. Verify codegen2 metadata tests assert records for representative inherent and typeclass impls while dynamic `implementations` output stays unchanged.
- [ ] 3.3 Reconstruct `ImplDecl` declarations in `metadata.ExportedDecls()` with placeholder bodies, the existing type and constraint conversion, and stable ordering. Verify type-inference tests resolve imported typeclass methods (for example `Slice.Len` through `IEnumerable`) and inherent methods (for example `lib.Widget.New`) from metadata-only package information.
- [ ] 3.4 Cover warm codegen3 builds where a cached dependency is consumed by a re-inferred importer. Verify a two-run integration test that changes only the importer resolves the imported typeclass and inherent methods, produces the same generated Go as a cold build, and passes `go build`.
- [ ] 3.5 Update embedded metadata fixtures and tests to the new schema version and update `docs/compiler/dynamic-typeclass-values.md` and `docs/compiler3/cache.md` to state that metadata carries recovered impl declarations and that schema changes reject stale artifacts. Verify the documented fields match the emitted metadata and the tests pass.

## 4. Dynamic boxing diagnostics

- [ ] 4.1 Return a failure reason from dynamic boxing resolution and thread it through explicit `as` conversions and expected-dynamic-type inference so no-candidate, ambiguous-candidate, and missing-or-incompatible-metadata failures are distinct. Verify type-inference tests assert the new diagnostic text for each case and existing boxing tests still pass.
- [ ] 4.2 Ensure the unique-implementation case with invalid or missing metadata names the producer dependency and the required constructor metadata or ABI/schema instead of reporting no unique compatible implementation. Verify with an inference test and an end-to-end compile using incompatible metadata.

## 5. Integration verification

- [ ] 5.1 Add an end-to-end compiler regression matching the reported scenario: `cmd/app` imports a listener package that imports a backend package declaring one `impl Backend[BackendType]`, with `value as backends.Backend` inside a conditional expression. Verify clean `mygo build`, cold `mygo --codegen3 build`, and a warm second codegen3 build succeed and dispatch to the selected implementation.
- [ ] 5.2 Run the affected suites with writable caches and record the commands and results in the task notes: `go test ./internal/mygo/metadata ./internal/mygo/typeinference2 ./internal/mygo/codegen2 ./internal/mygo/codegen3 ./internal/mygo/compiler ./cmd/mygo`. Verify the codegen3 repository-clean and cache tests pass.
- [ ] 5.3 Record the fix in `HISTORY.md` and update any `KNOWN_ISSUES.md` entry the change resolves. Verify the recorded statements match the commands and results from 5.2.
