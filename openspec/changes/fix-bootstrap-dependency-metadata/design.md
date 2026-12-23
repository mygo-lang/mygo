# Design

## Context

`BootstrapState` in `internal/mygo/compiler/bootstrap.mygo` tracks per-run source caches, completed packages, and dependency data. Four current behaviors combine to produce the failures in [proposal.md](proposal.md):

- `syncBootstrapMyGO` creates its state with `GenerateImportFiles=false`. Walking an importer's imports therefore compiles each imported package through inference only. A dependency's generated Go and `zz_mygo_metadata.gen.go` appear only when `syncBootstrapDirs` reaches that directory in lexical order.
- `bootstrapCollectMyGoPkgInfos` always sets `DynamicMetadataJSON` from `bootstrapMetadataJSON(depDir)`, which reads metadata from the dependency source directory.
- `codegen3` sets `GenerateImportFiles=true` and writes generated output, including `zz_mygo_metadata.gen.go`, under the build or cache output root. `bootstrapCollectMyGoPkgInfos` still reads the source directory, so dependency metadata is empty during codegen3 inference.
- A verified codegen3 cache hit fills `SourcesCache` and `TypedSourcesCache` from `metadata.ExportedDecls()`. That function reconstructs exported types, functions, interfaces, aliases, and values, and omits `impl` declarations. Typeclass instance collection and imported impl method projection then have no implementation to resolve.

`metadata.Implementations` records typeclass implementations for dynamic boxing, including methods marked unsupported by the dynamic adapter ABI. It omits inherent impls and does not preserve whether an impl was written in anonymous default form (`impl Interface[Args]`).

## Goals / Non-Goals

**Goals:**

- Make dependency generated output and metadata exist before an importer is inferred in `sync`, `build`, and `test`, for any root selection.
- Source dependency metadata from the build record of the package compiled or restored from cache in this run, with the source-directory metadata file as a fallback for packages that are not compiled in this run.
- Make package metadata sufficient to reconstruct importer-visible `impl` declarations for typeclass and inherent method resolution.
- Keep written-file reporting deterministic and duplicate-free, and keep generated Go for programs that already compile unchanged.

**Non-Goals:**

- Changing dynamic boxing syntax, selection rules, evaluation order, or the dynamic adapter ABI.
- Changing cache key composition or the layout of codegen3 cache entries beyond the metadata payload and schema version.
- Runtime dispatch to implementations whose package was never generated to Go.
- Completing codegen3 Go emission for cross-package dynamic boxing and dispatch calls. Codegen3 already lacks the consumer wrappers and qualification for that path; this change covers inference, packaging metadata, and generated declaration evidence.
- Reworking editor analysis beyond retaining the existing disk metadata fallback.

## Decisions

### Generate workspace dependencies during the import walk

Enable dependency code generation in the sync state for imported MyGO packages whose sources are available in the workspace, matching the behavior the single-package `CompileDirBootstrap` entry already uses. Keep Prelude inference-only because its generated files ship with the compiler. Packages with no `.mygo` sources remain metadata-only.

This makes generated Go and metadata exist before an importer needs them and removes the dependency on directory name order. It also fixes subdirectory roots such as `mygo sync internal/listener` and `mygo build ./cmd/app`, whose imports live outside the selected root.

Alternatives considered:

- Topological ordering of `bootstrapMygoDirs`: fixes `sync .` when every producer is inside the root, and leaves subdirectory roots and `build ./cmd/app` with dependencies outside the root unresolved.
- Computing metadata during the inference-only dependency pass while leaving dependency Go ungenerated: inference could box values, but the importer's generated Go references producer symbols such as `NewMygoDynamicBackend` and impl helpers that only codegen emits.
- Generating dependencies from a `go build` overlay: changes the CLI's file-output contract and duplicates the codegen3 overlay path.

`state.Compiled` already memoizes completed packages, so a dependency reached from an import walk is generated once and the later sync-loop visit reuses it. `syncBootstrapDirs` deduplicates the returned file list while preserving sorted order. The `CompileDirBootstrap` return contract stays as it is today.

### Carry emitted metadata in the build state

Add a metadata record to `BootstrapState` keyed by package directory. Populate it whenever a package's metadata is produced:

- codegen2 completion in `bootstrapFinishPackage`, from the generated map's `zz_mygo_metadata.gen.go` entry;
- codegen3 completion in `bootstrapFinishCodegen3Package`, which already computes `metadataSource`;
- a verified codegen3 cache hit, from the cache entry's `zz_mygo_metadata.gen.go`.

`bootstrapCollectMyGoPkgInfos` sets `DynamicMetadataJSON` from this record when present and falls back to `bootstrapMetadataJSON(depDir)` otherwise. The fallback covers precompiled packages, Prelude, and editor analysis where no compilation state exists.

Metadata belongs to the compiled package, and its location on disk is an implementation detail of the backend. Recording it at emission removes the codegen3 dependency on source-directory files and prevents an older file on disk from shadowing metadata produced in the current run.

Alternatives considered:

- Reading metadata from the codegen3 output directory: cache hits never materialize package files into that directory, and external packages use staged copies with different roots.
- Computing metadata in the inference-only pass: duplicates the metadata walk and cannot include the generated-source digests that on-disk metadata carries.

### Record importer-facing impl declarations in metadata

Extend `metadata.PackageMetadata` with a list of importer-facing impl records emitted by `codegen2` alongside the dynamic implementations. Each record keeps the impl type parameters, target type expression as written, optional interface type and arguments (absent for inherent and anonymous default impls), and method signatures: name, method type parameters, parameters, results, and `using` constraints. Method bodies are omitted.

`metadata.ExportedDecls()` reconstructs `ast2.Decl.ImplDecl` entries from these records, using the existing `metadata.Type` to `ast2.TypeExpr` conversion and the package's import alias table. Reconstructed function and impl method bodies use the same inline-Go placeholder convention as synthesized dynamic API declarations so inference checks signatures without bodies. Reconstruction order is deterministic. Type reconstruction treats Prelude types as implicitly in scope and keeps a distinct `set` descriptor so `Set` and `Slice` rebuild as written instead of collapsing to the same name.

Bump `SchemaVersion` so metadata from an older compiler fails the existing compatibility validation and the dependency is reported instead of silently missing methods. `AdapterABI` stays unchanged because dynamic wrapper and adapter calling conventions do not change.

Alternatives considered:

- Parsing dependency sources on a codegen3 cache hit: conflicts with the cache's warm-build guarantee against repeated source parsing, and does not help source-free metadata packages.
- Storing the impl summary only in codegen3 cache entries: creates a second declaration format and leaves codegen2 metadata consumers unchanged and still incomplete.
- Reconstructing impls from the existing `Implementations` list: inherent impls are absent, and anonymous default impls cannot be distinguished from named typeclass impls, which affects instance collection and helper symbol derivation.

### Report metadata failures as metadata failures

Keep candidate selection in `resolveDynamicBoxingImpl`, and return a reason for resolution failure instead of collapsing every failure into `Option`. When no candidate exists or several match, keep the missing or ambiguous implementation diagnostic. When exactly one candidate exists but its producer's metadata is absent or fails validation, report the dependency and the missing or incompatible constructor metadata, including the expected schema or adapter ABI when available.

The current message asserts that no unique implementation exists when the implementation is unique, which points readers at the wrong package and construct.

### Keep the source-directory metadata path for precompiled packages

`metadata.ReadDir` remains the way to consume a package that ships generated Go and metadata without `.mygo` sources, and remains the editor fallback. Same-run packages prefer the build-state record, so fresh metadata wins over a leftover file on disk.

## Risks / Trade-offs

[Sync generates files for dependencies outside the requested directory] -> Limit on-demand generation to workspace packages whose sources are writable, document that `sync <dir>` and `build <dir>` generate imported workspace packages, and cover the behavior in workflow tests.

[Duplicate entries or changed order in the written-file result] -> Deduplicate in the sync accumulator and sort before returning. Tests assert each path appears once and that `CompileDirBootstrap` still returns its transitive list.

[Schema bump rejects metadata generated by the previous compiler] -> The existing validation already reports the dependency and version mismatch. Cache invalidation follows compiler identity. Regenerate checked-in generated outputs and document that precompiled dependency metadata must be rebuilt.

[Reconstructed impl declarations name helpers differently from source] -> Keep the original impl form in metadata and reuse the existing naming helpers. Add warm/cold parity tests that compare generated Go for typeclass methods, anonymous default impls, and inherent methods.

[Extra dependency codegen changes stage timings] -> `state.Compiled` prevents repeated generation per package. Update timing-sensitive tests only for ordering and assert each package is still generated once.

[Metadata files grow with impl records] -> Method bodies are omitted and records are sorted. Metadata already lives in its own generated file and its digests cover the file content.

## Migration Plan

No source changes are required. Rebuild the compiler, then regenerate the checked-in `.gen.go` files affected by compiler changes and by the metadata format (compiler, Prelude, libraries, LSP). Codegen3 cache entries are invalidated by compiler identity and the metadata schema change. Projects that fail on a clean sync or codegen3 run rebuild with the new compiler. Existing metadata artifacts that fail the schema check produce the standard compatibility diagnostic and must be regenerated.

## Open Questions

None.
