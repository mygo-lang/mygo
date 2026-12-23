# Proposal

## Why

Cross-package dynamic typeclass values work in the default codegen2 pipeline and reach codegen3's inference and packaging stages, but codegen3 does not emit complete Go for them. On a project with interface `Show` declared in `contracts`, an implementation `impl WidgetShow: contracts.Show[Widget]` in `backend`, and `w as contracts.Show` in `app`, `mygo --codegen3 build` generates Go that fails to compile.

Three gaps combine:

- The producer package emits no `MygoDynamicAdapter...` functions for `impl WidgetShow: contracts.Show[Widget]`, because `codegen3/impl.mygo` matches hidden parameters against the written impl target (`WidgetShow`) instead of the interface's first type argument (`Widget`) and skips generic impls.
- The consumer package gets no generated dynamic API (interface alias, per-implementation constructors, and dispatch functions such as `MygoDynamicShowCallShow`). Type inference injects those declarations for both backends, and codegen2 emits them from dependency metadata, while codegen3 does not generate the corresponding Go.
- `DynamicBoxExpr` in `codegen3/expr.mygo` emits an unqualified `NewMygoDynamicShow(...)`, ignoring the interface package and constructor name carried by the typed expression.

The result is undefined symbols in generated Go (`NewMygoDynamicShow`, `MygoDynamicShowCallShow`, and missing producer adapters) instead of runtime dispatch matching codegen2.

## What Changes

- Emit producer dynamic adapters in codegen3 with the same naming, hidden-parameter selection, and adapter ABI as codegen2: derive the dynamic target from the interface's first type argument and support generic impls wherever the adapter ABI permits.
- Generate the consumer-side dynamic typeclass API for codegen3 packages from dependency metadata, matching codegen2's interface alias, constructor wrappers, and dispatch functions, and include that generated file in codegen3 output, cache entries, manifests, and overlays without writing beside sources.
- Lower `DynamicBoxExpr` in codegen3 through the generated constructor wrapper (or interface-qualified constructor when no wrapper applies), and lower dynamic interface method calls through the generated dispatch functions with exact imports and generic method type arguments.
- Add differential and runtime regression tests for cross-package dynamic boxing and dispatch on codegen2 and codegen3, including cold and warm codegen3 builds, generic interface methods, and unsupported dynamic method diagnostics.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `bootstrap-codegen3`: Require codegen3 to emit complete cross-package dynamic-typeclass boxing, producer adapters, dispatch API, and matching runtime behavior.
- `language/dynamic-typeclass-values`: Require dynamic values and dispatch APIs to behave identically across both bootstrap backends.

## Impact

Affected areas are `internal/mygo/codegen3/impl.mygo`, `internal/mygo/codegen3/expr.mygo`, codegen3 declaration, import, and emission modules, `ir3` dynamic adapter and instance-call handling, and `internal/mygo/compiler/codegen3_pipeline.mygo` output and cache integration. Reusing codegen2's dynamic API naming and metadata schema keeps cross-backend adapters interchangeable. No language syntax or metadata schema changes are intended.
