# Design

## Context

See `proposal.md` for motivation and `specs/codegen-emission-performance/spec.md` for the behavior contract.

The shared provenance implementation in `internal/mygo/codegen2/goast` serves both backends. Codegen2 marks generated nodes and statements at expression granularity. Codegen3 marks whole declarations. Both call `ApplyLineDirectives` after formatting generated Go.

Codegen2 already prepares package-level data once in `GenerateFilesCore`, including the package index, mutual tail-call plans, and package imports. Codegen3 builds a `PackageEmissionContext`, but each file still resets package-wide canonical state and recomputes alias and Go import lists. `NeedsPreludeImportWithHelpers` also rebuilds its local helper name map for every file.

In codegen3, a function body can be scanned separately for join presence, self-tail presence, hoists, join targets, and jump labels before emission. `join.mygo` owns all of these scans and has reached 1762 lines. `match.mygo` and `boundary.mygo` are also large enough that their separate responsibilities have become harder to follow.

## Goals / Non-Goals

**Goals:**

- Remove per-node structural hashing from the common provenance path for codegen2 and codegen3 while retaining the existing fallback and public API.
- Reuse package-wide emission data across codegen3 output files and reduce repeated generated-Go declaration walks.
- Reduce full-tree scans during codegen3 function-body analysis and represent the collected data clearly.
- Split the shared provenance Go files and the large codegen3 emission modules by responsibility.
- Use MyGO `impl`, `Set`, prelude collection operations, and existing typeclasses where they improve readability without adding hot-path dispatch.

**Non-Goals:**

- Change generated Go text, imports, line directives, diagnostics, cache keys, cache format, CLI behavior, language semantics, or generated ABI.
- Add parallel compilation or change optimizer pass order.
- Rewrite the Go formatter or replace `go/format`.
- Reorganize codegen2 lowering modules such as `translate_ast.mygo`, `tailcall.mygo`, and `decls.mygo`.
- Introduce a generic typeclass visitor across every IR node in hot emission code.

## Decisions

### Direct provenance pairing with a structural fallback

`Origins` will store explicit marks with a sequence number instead of writing every descendant into a node map. During traversal, the effective origin comes from the earliest mark on the node or an ancestor. This reproduces the current first-mark-wins behavior. The exported Go API used by codegen2 and codegen3 stays unchanged.

After formatting, `ApplyLineDirectives` will walk the generated declarations and the reparsed source tree in preorder. When node types and scalar fields correspond, the walker records ranges directly. A mismatch, such as a printer-inserted wrapper node, switches the file to structural matching. The structural fallback can use a compact typed digest in place of reflection, string concatenation, and SHA-256.

The reparsed tree uses `parser.SkipObjectResolution` because provenance ignores object and scope fields. Line origins are built from ordered node ranges and ordered line starts, avoiding the `queues`, `consumed`, and directive maps plus the final sort.

Alternatives considered:

- Keep the existing structural key algorithm and only replace its implementation. This is lower risk, but it still hashes every node in both trees.
- Record offsets from `go/printer` directly. This would avoid reparsing, but it depends on printer internals and risks changing formatting.

The direct pairing path handles the common case. The structural fallback keeps behavior stable when formatting changes tree shape.

### Split `goast` provenance by internal responsibility

The Go provenance code will be separated into cohesive files for origin marks, range matching, and line directive insertion. Exported names and call shapes stay the same. Go remains the implementation language here because these files operate on `go/ast` values and are shared with codegen2.

### Prepare codegen3 package emission data once

`PackageEmissionContext` will hold the package-wide canonical package set, canonical alias set, compact enum set, Go import paths, helper name set, and the package-level flags used by per-file emission. Ordered output fields remain `Slice` values. Membership checks use `Set` where the lookup sits on emission paths.

`PackageEmissionContext` will expose small query methods through `impl` to keep `generateFileWithContext` readable. These helpers stay monomorphic. They add no dictionary values or dynamic dispatch.

Generated-Go analysis will gain one entry point that returns referenced import aliases and whether prelude helpers are needed. Existing single-purpose functions remain as wrappers for compatibility. The combined walk uses the context helper set rather than rebuilding a map per file.

Codegen2 keeps its existing package preparation in `GenerateFilesCore`. Its main gain comes from the shared provenance path. Any codegen2 change beyond that stays limited to integration points unless a measurement identifies another repeated package-wide cost.

### Consolidate codegen3 join analysis

Function-body lowering will use two stages. A light presence scan returns whether the body has a join and whether it has a self tail. When a join exists, one combined scan collects hoisted locals, join targets, and referenced labels into a `JoinFacts` value. A function without joins does not allocate or collect join data.

`JoinFacts` will use `impl` methods for accumulation and a `Set` for label deduplication. Ordered hoist entries stay in a `Slice` because declaration order affects generated output.

A generic typeclass visitor over `ir3.ExprKind` could remove more repeated switches, but it would put dictionary or generic dispatch on every visited node. The design keeps concrete helper functions and uses `impl` methods at the accumulator boundary. A generic visitor can be evaluated later if a benchmark shows the dispatch cost is acceptable.

### Split large codegen3 emission files by responsibility

The codegen3 module layout will use these responsibility boundaries:

- Split `join.mygo` into join presence and fact collection, join statement emission, and join control-flow helpers.
- Move package entry and imports, expression lowering, and declaration lowering out of `codegen3.mygo` into separate files.
- Separate switch lowering from enum layout helpers in `match.mygo`.
- Divide `boundary.mygo` into FFI boundary lowering and dynamic-value boundary lowering, with inline-Go boundary helpers in the file that owns their callers.
- Split `codegen3_test.mygo` along the same feature boundaries when the move would otherwise leave a single oversized test file.

Each split follows a responsibility boundary, and a line count does not decide the split. Checked-in `zz_*.gen.go` and `zz_*.gen_test.go` outputs are regenerated with the project workflow, and obsolete generated files from removed source names are deleted.

## Risks / Trade-offs

- [Printer changes tree shape in ways direct pairing misses] -> Validate node type and scalar fields during pairing, fall back to structural matching on the first mismatch, and compare generated bytes for codegen2 and codegen3 fixtures.
- [Lazy marks change first-mark-wins behavior] -> Keep mark sequence numbers, test ancestor and descendant mark orders, and compare source and support directives against existing outputs.
- [Prepared sets add cost to tiny packages] -> Build them once per package, keep ordered output in slices, and include small and many-file workloads in measurements.
- [Join consolidation changes labels, hoists, or guard fallback ordering] -> Add join-heavy output parity tests, including nested joins, guarded switches, jumps, and hoisted locals.
- [Generic helpers slow a hot path] -> Keep per-node traversal concrete and monomorphic, use `impl` and `Set` at boundaries, and profile before widening the abstraction.
- [Split source files change checked-in generated files] -> Verify byte parity on identical source inputs before the split, then regenerate all affected `zz_*.gen.go` files and run repository-clean and differential checks.
- [Compiler package benchmarks need module downloads] -> Record the local measurement limitation and run the end-to-end suite in an environment with the module cache or network available.

## Migration Plan

No user-facing or on-disk migration is required. The provenance fast path keeps a structural fallback, and cache formats do not change. Rollback is a normal code revert.

Implementation starts by recording baseline measurements and byte snapshots on the current source layout. It then changes the provenance path, codegen3 emission context, join analysis, and file layout in reviewable steps. Each step reruns output parity checks. When `.mygo` files are split, generated Go files are regenerated through the established workflow and obsolete generated files are removed.
