# Proposal

## Why

A clean multi-package build can fail with `cannot dynamically box ...: no unique compatible implementation with constructor metadata` when the concrete type has exactly one matching `impl`. Dynamic boxing reads the dependency's implementation metadata from `zz_mygo_metadata.gen.go` beside the dependency sources. In `sync` that file is written only when the dependency itself is processed, which depends on directory name order, and under `codegen3` it is never written beside the sources at all. A related defect drops imported `impl` declarations when a dependency is loaded from metadata, so a warm `codegen3` build rejects static typeclass and inherent method calls such as `Slice.Len` and `lib.Widget.New`.

The same ordering problem leaves `mygo build ./cmd/<pkg>` on a fresh checkout without generated Go for imported in-module packages.

## What Changes

- Make bootstrap `sync` and `build` generate in-workspace MyGO dependencies before the importing package is inferred, matching the transitive contract of `CompileDirBootstrap`. Keep Prelude and metadata-only dependencies out of on-demand generation, and keep the returned written-file list deterministic and duplicate-free.
- Carry each package's emitted metadata in the bootstrap build state and let dependency collection read that record before falling back to `zz_mygo_metadata.gen.go` in the source directory. Populate the record for codegen2 generation, codegen3 generation, and verified codegen3 cache hits.
- Record importer-facing `impl` declarations in package metadata and rebuild them in `metadata.ExportedDecls`, so dependencies loaded from metadata still expose typeclass and inherent methods to inference. Bump the metadata schema version so stale artifacts fail validation instead of silently losing methods.
- Report missing or incompatible constructor metadata distinctly from a missing or ambiguous implementation in dynamic boxing diagnostics.
- Add regression coverage for a clean project whose `cmd` package sorts before its backend package, for cold and warm codegen3 sync runs, and for `mygo build ./cmd/<pkg>`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `bootstrap-workflow-parity`: Require dependency-first generation during sync and build, including duplicate-free deterministic file reporting.
- `language/dynamic-typeclass-values`: Require boxing metadata produced by the same build to be usable regardless of pipeline or directory order, and require diagnostics to separate missing metadata from missing or ambiguous implementations.
- `bootstrap-codegen3`: Require cross-package declarations and dynamic-dispatch metadata to come from the compiled package or its verified cache entry, and require warm cache hits to preserve imported impl declarations.
- `bootstrap-cross-package-method-dispatch`: Require typeclass and inherent method calls on an imported package to still type-check when that package is described by metadata rather than parsed source.
- `codegen3-compilation-performance`: Require a verified warm cache hit to preserve importer-visible impl methods so warm and cold builds accept the same programs.

## Impact

Affected code includes `internal/mygo/compiler/bootstrap.mygo`, codegen2 metadata emission, codegen3 pipeline and cache metadata loading, `internal/mygo/typeinference2/dynamic_boxing.mygo`, and `internal/mygo/metadata`. Checked-in `zz_*.gen.go` compiler outputs are regenerated after the MyGO source changes. Source syntax, CLI flags, cache key structure, and generated Go for programs that already compile stay unchanged.
