# Design

## Context

Go FFI imported types expose fields and methods through `GoPackageEntry` descriptors, and MyGO code may declare `impl` blocks on those types. Two emission paths currently assume shapes that exclude those impls:

- `internal/mygo/typeinference2/env.mygo` predeclares impl methods under `<receiverName>.<methodName>`; when the receiver is a Go FFI type written with a package qualifier, the key is `http.Client.New`. Both codegen backends use heuristics for imported enum variant constructors: codegen2 `translate_ast.mygo` (`translateEnumVariantCallAst` / `importedEnumVariantCtor`) accepts any env entry at `alias.Enum.Variant`, and codegen3 `enum_ctors.mygo` (`qualifiedVariant` / `qualifiedEnumMatches`) accepts a call whose result type is qualified `alias.Enum`. Both therefore rewrite `http.Client.New(...)` to `http.Client__New__Ctor(...)` even though the registered definition is the local impl helper `MygoIN11http_ClientM3New(...)`.
- Go FFI callback adaptation already exists for call arguments (`adaptGoCallbackArguments` / `adaptGoCallbackValue` in `codegen2/translate_ast.mygo`). Go FFI struct literal fields are translated from the MyGO-visible field type table (`translateAstCompositeField`), so a field typed `func(...) error` appears as a MyGO function returning `Result[(), Error]`. `Zero()` then emits `Zero[func(...) Result[..., error]]()` instead of a value assignable to the raw Go field type.

See [proposal.md](proposal.md) for the user-visible failures.

## Goals / Non-Goals

**Goals:**

- Lower static impl method calls on Go FFI receiver types to their generated impl helpers in codegen2 and codegen3.
- Make imported enum variant constructor lowering require verified MyGO enum ownership in both backends.
- Extend the existing Go callback boundary adaptation to Go FFI struct-literal fields, preserving nil and zero callback semantics.
- Keep ordinary Go FFI selectors, enum constructors, and unaffected generated Go unchanged.

**Non-Goals:**

- Changing the Go FFI type mapping or callback result boundary rules.
- Adding support for non-function Go callback-shaped fields (for example channels or arbitrary structs) beyond the existing adapters.
- Changing enum layout, impl helper naming, metadata schema, or language syntax.

## Decisions

### Gate enum-constructor lowering on actual enum ownership

Do not treat the presence of an `alias.Enum.Variant` environment entry or a matching result type as evidence of an enum variant constructor. In codegen2, `importedEnumVariantCtor` will require the alias to identify an imported MyGO package and the lookup to resolve to that package's enum variant ownership table. In codegen3, `qualifiedVariant` will require the qualified type to be an enum declared in the aliased MyGO package (using the IR package type shapes and declarations), rather than checking `qualifiedEnumMatches` alone. Local enum constructors keep using the authoritative local enum table.

Alternatives considered:

- Moving impl methods on qualified receivers to a private env-key namespace. This decouples the two lookups at the source, but touches every ordinary and impl method lookup path; an ownership check at the enum lowering boundary is smaller and leaves existing key conventions stable.

### Dispatch static Go FFI receiver impl calls through impl helpers

In codegen2, `translateImplMethodCall` already looks up `$static$<alias>.<Type>.<method>` candidates and emits the mangled helper; ensure the candidate table and call path include impls declared on Go FFI receiver types and that the enum constructor path yields to it. In codegen3, extend static instance-call rewrite (or impl call lowering) to recognize a qualified receiver (`alias.Type.StaticMethod`) and emit the same helper symbol through `codegen2.InherentImplSymbol` / `InterfaceImplSymbol` naming. Ordinary Go methods and fields on Go FFI values continue to lower as Go selectors.

### Adapt callback values in Go FFI struct literal fields

Struct-literal field translation keeps the MyGO field type for inference, but the emitted Go value must fit the raw Go field type. For fields of a Go FFI imported struct whose raw Go type is a function type with the callback error ABI, apply the existing callback adapter: non-zero MyGO callbacks returning `Result[(), Error]` wrap `Ok(())` as nil and `Err(e)` as the Go error for lone-error and `(struct{}, error)` field shapes; a native Go callback passes through; and `Zero()` for a callback field emits the raw Go function zero value so nil remains nil. Reuse the existing `GoCallbackErrorReturnArity` and adapter helpers so every caller shares one conversion rule. The same rule applies in codegen3's struct-literal lowering.

Alternatives considered:

- Broadening every Go FFI function-typed expression to raw Go signatures. That would lose the `Result` view callers rely on and change unrelated signatures; adapting only at the struct-field assignment boundary keeps the visible type model intact.

## Risks / Trade-offs

[Enum ownership checks may reject existing enum-constructor call shapes] -> Verify all existing codegen2 and codegen3 enum tests and add explicit success cases for local and imported enum variants alongside the new negative case for a Go FFI receiver impl method.

[Callback wrappers can change nil semantics] -> Treat `Zero()` and zero callback values separately and test that an assigned `CheckRedirect: Zero()` field is nil in Go, while a non-zero callback runs and propagates errors correctly.

[Codegen3 static impl call path may differ from codegen2] -> Share helper naming through `codegen2.InherentImplSymbol` and `InterfaceImplSymbol`, add parity tests on both backends, and run the full compiler and FFI test groups.

[Callback fields may appear in embedded or nested Go FFI structs] -> Resolve the raw Go field metadata through the Go FFI package descriptor for the field owner and add coverage for nested or externally constructed structs where practical.

## Migration Plan

No source migration. Rebuild the compiler and regenerate checked-in generated Go after the MyGO compiler changes. Existing programs without an `impl` on a Go FFI receiver or callback-valued Go struct literal fields keep their generated output.
