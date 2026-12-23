# Design

## Context

Type inference already produces the synthetic cross-package dynamic API declarations for both backends through `codegen2.DynamicDispatchDeclsDiagnostic` in `internal/mygo/compiler/bootstrap.mygo`. Codegen2 emits matching Go through `appendDynamicMetadataOutputWithDecls` and `dynamicDispatchSourceWithLocalResult`, which read dependency metadata (`Implementations`) and write the consumer's constructor wrappers, interface alias, and dispatch functions.

Codegen3 currently stops before that emission:

- `codegen3/impl.mygo` `dynamicAdaptersGo` matches the hidden method parameter against `ImplData.TargetType`, the written impl target (for example `WidgetShow`), rather than the interface's first type argument (`Widget`), and returns no adapters for generic impls. The generated Go therefore lacks `MygoDynamicAdapter...` functions.
- `codegen3/expr.mygo` lowers `DynamicBoxExpr` to unqualified `NewMygoDynamic<Interface>(payload, id)` and ignores `interfacePackage` and `constructorName`.
- Codegen3 emits no consumer-side dynamic API file, so injected names such as `MygoDynamicShowCallShow` and `MygoDynamicShowFromBackendWidgetShow` have no Go definitions.

See [proposal.md](proposal.md) for the failure.

## Goals / Non-Goals

**Goals:**

- Emit producer adapters in codegen3 with the same symbols and adapter ABI as codegen2, deriving the dynamic target from the interface's first type argument.
- Emit the consumer dynamic API for codegen3 packages from dependency metadata and include it in codegen3 per-build output, cache entries, manifests, and overlays without writing beside sources.
- Lower `DynamicBoxExpr` and dynamic method calls to that API with correct qualification, imports, and generic method type arguments.
- Keep generated behavior, diagnostics, and runtime output equivalent to codegen2.

**Non-Goals:**

- Changing the dynamic adapter ABI, wrapper names, metadata schema, or language syntax.
- Adding dynamic support for methods the adapter ABI cannot express (callbacks containing the hidden type, additional hidden-type operands, or unsupported impl type-parameter captures).
- Supporting codegen3 repository layouts outside the existing cache and overlay contract.

## Decisions

### Reuse the codegen2 dynamic API contract and generator

Use codegen2's dynamic API naming and declaration generation as the single source of truth. Codegen3 consumer packages will obtain the same dynamic API declarations (interface alias, per-implementation constructor wrappers, dispatch functions, and referenced imports) from dependency metadata. The emission path can reuse codegen2's dynamic dispatch source generation or a shared declaration builder, then include the produced file in codegen3 generated output and cache manifest. Keeping the file name and symbol names aligned with codegen2 preserves rollback and interchange and lets the existing synthetic inference declarations resolve.

Alternatives considered:

- Writing a separate codegen3-only dynamic API generator. This duplicates symbol derivation, adapter naming, unsupported-method gating, and generic method handling, making cross-backend drift likely.
- Qualifying every `NewMygoDynamic<If>` call and asking each consumer to implement dispatch locally in IR. This still needs the consumer dispatch functions for interface method calls and would diverge from codegen2's public generated API.

### Derive producer adapters from the interface's dynamic target

In `codegen3/impl.mygo`, when an impl has an interface, treat the first interface type argument as the dynamic target (the erased payload type) for hidden-parameter matching and adapter generation, matching codegen2 metadata semantics. Keep helper and adapter symbol naming identical through the shared `codegen2` naming helpers. Apply the adapter ABI gate consistently: generic impls or method shapes that codegen2 marks unsupported produce no adapter and retain the same diagnostics rather than codegen3-only rules.

### Lower boxing and dynamic calls through the emitted API

`DynamicBoxExpr` carries the interface package, interface name, implementation ID, and constructor name. Lower it to the generated consumer constructor wrapper (for example `MygoDynamicShowFromBackendWidgetShow(w)`) when present, or to a package-qualified `contracts.NewMygoDynamicShow(...)` fallback. Ensure the interface and producer package aliases are in the file's exact import set. Dynamic interface method calls are already materialized as injected calls to the consumer dispatch functions; codegen3 call lowering must emit them with the receiver argument, call arguments, and explicit type arguments for generic methods, and resolve their definitions from the generated dynamic API file.

### Integrate generated dynamic API with codegen3 outputs

Treat the generated dynamic API file as generated support code in the codegen3 output root. Record it in the package cache manifest and summary inputs so warm cache hits reuse and validate it with the same dependency keys. Do not write it beside `.mygo` sources. Attribute it according to the generated support-code diagnostics rules (generated filename, no invented MyGO location) and keep output deterministic.

## Risks / Trade-offs

[Adapter naming or hidden-parameter selection can differ from codegen2] -> Use shared codegen2 naming helpers and compare emitted Go between backends in differential tests for generic and non-generic fixtures.

[Sharing codegen2 source generation in codegen3 may bypass codegen3 provenance rules] -> Wrap generated support files with the established generated-file attribution and verify line directives and repository-clean behavior in codegen3 tests.

[The dynamic API file must participate in cache invalidation] -> Include dependency metadata and the generated file in package input keys and manifest, then test cold versus warm output parity and dependency-change invalidation.

[Unsupported method shapes may leak invalid Go in codegen3] -> Reuse codegen2's supported and unsupported metadata gating and add rejection tests for callback and hidden-type shapes.

## Migration Plan

No source migration. Rebuild the compiler and regenerate checked-in generated outputs if compiler sources change. Existing cache entries are invalidated by compiler identity; the metadata schema and adapter ABI remain unchanged.
