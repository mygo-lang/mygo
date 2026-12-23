# Proposal

## Why

A MyGO package that declares several anonymous default implementations for the same typeclass (for example `impl Backend[SMTPBackend]`, `impl Backend[SendPulseBackend]` and `impl Backend[DispatchBackend]`) fails to build with codegen3. The generated Go contains one `MygoIN7BackendM4Send` helper per implementation, so Go reports a redeclaration. Producer packages also omit the dynamic adapter functions that `zz_mygo_dynamic.gen.go` and exported metadata expect, which leaves undefined symbols.

codegen2 normalizes `impl Interface[Concrete]` to the equivalent named implementation before symbol generation. codegen3 consumes IR directly and never performs that step, so the two backends disagree on helper and adapter names for accepted source.

## What Changes

- Normalize anonymous default impl declarations during codegen3 lowering, using the first interface type argument as the implementation target and the original interface application as the interface clause. Match codegen2's existing behavior.
- Generate distinct helper symbols and dynamic adapter symbols for each anonymous default implementation, and make them match the adapter names published in package metadata and used by dynamic consumer code.
- Normalize the instance method table used by codegen3 so receiver-style calls resolve to the same helper symbols that codegen3 emits.
- Add regression coverage that compiles generated Go for a package with multiple anonymous default implementations of one interface, and that exercises cross-package dynamic boxing through that interface.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `bootstrap-codegen3`: require anonymous default impl declarations to emit distinct helpers and matching dynamic adapters, with generated Go that builds.
- `language/dynamic-typeclass-values`: define anonymous default impl declarations as typeclass implementations for their concrete argument, with consistent naming and evidence across bootstrap backends.

## Impact

- `internal/mygo/ir3` (IR lowering and normalization of impl declarations)
- `internal/mygo/codegen3` (impl symbol and dynamic adapter emission)
- `internal/mygo/codegen2/impl_names.mygo` (instance method table used by codegen3)
- Compiler tests for codegen3 dynamic dispatch and multi-implementation packages
