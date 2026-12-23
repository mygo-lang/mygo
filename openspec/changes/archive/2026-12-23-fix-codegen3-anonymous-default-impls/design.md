# Design

## Context

See `proposal.md` for the motivation. The relevant current state is that `ast2.Decl.ImplDecl` stores the anonymous form `impl Interface[Concrete]` as `iface = None` with `target = NamedType(Interface, [Concrete, ...])`.

codegen2 translates an impl declaration through `dynamicNormalizeImpl` in `internal/mygo/codegen2/decls.mygo`. That helper detects a declared generic interface in the target and rewrites the declaration to the named form, with `target = args[0]` and `iface = Some(originalTarget)`, before symbol stems, dynamic adapter names, receiver paths, and helper references are derived.

codegen3 works from `ir3`. `ir3.BuildPackageWithInterfacesAndRequirements` builds the package and calls `ir3.ResolveDictionaryCalls`. The codegen3 pipeline then rewrites instance-style calls through `BuildInstanceMethodTableAt`, runs the optimizer, and calls `codegen3.GenerateFiles`. `ir3.ImplData` currently preserves the raw target and interface fields. In `internal/mygo/codegen3/impl.mygo`, `implSymbol` falls back to `InherentImplSymbol(data.ReceiverName)` when `Interface` is `None`, and `dynamicAdaptersGo` returns no adapters for that case.

The metadata and dynamic consumer generators already understand the anonymous form. `dynamicMetadataImplInterface` in `internal/mygo/codegen2/dynamic_metadata.mygo` records the concrete target and computes adapter symbols from the interface and its first type argument. That is why metadata and `zz_mygo_dynamic.gen.go` refer to `MygoIT...` adapter symbols while codegen3 emission produces `MygoIN7Backend...` helpers and no adapters.

The instance method table used by codegen3 comes from `codegen2.BuildInstanceMethodTableAt`. Its `instanceImplStem` and `instanceReceiverHead` also see the raw anonymous form, so the table disagrees with the symbols codegen3 is expected to emit.

## Goals / Non-Goals

**Goals:**

- codegen3 emits distinct helper symbols and matching dynamic adapter symbols for every anonymous default implementation of a declared generic interface.
- Generated Go for packages with multiple anonymous default implementations of the same interface builds and dispatches to the selected implementation.
- codegen3 instance-method resolution uses the same helper symbol that emission produces.
- codegen2 and codegen3 agree on the symbol names and dispatch behavior for this accepted source form.

**Non-Goals:**

- No MyGO syntax changes and no new impl form.
- No metadata schema, adapter ABI, or cache format change. Existing metadata already describes anonymous default implementations.
- No change to dictionary resolution rules for `using` constraints.
- No reclassification of inherent generic impl declarations such as `impl[A] Box[A]`.

## Decisions

### Normalize anonymous default impls in IR3 after dictionary resolution

Add an IR3 normalization step applied to the package returned by `ResolveDictionaryCalls` in `BuildPackageWithInterfacesAndRequirements`. The pass receives the generic interface declarations available from the package sources and external package interfaces. For each `ImplDecl` with `Interface = None` and a target that is `NamedType(name, args)`:

- require at least one type argument.
- require that `name` resolves to a declared interface with at least one type parameter.
- set `Interface = Some(originalTarget)`.
- set `Target = args[0]`.
- set `TargetType = lowerTypeExpr(args[0])`.
- set `ReceiverName = implReceiverName(args[0])`.
- set the declaration name to `impl:` followed by the normalized receiver name.

Declarations whose target is not a declared generic interface, or whose interface has no type parameters, stay unchanged. This keeps inherent generic impls inherent.

Every codegen3 consumer reads `Interface` and `Target` to decide whether the declaration is a typeclass implementation and which stem to generate. Normalizing once makes helper symbols, adapter emission, local helper name lists, and receiver information agree with codegen2. Running the pass after dictionary resolution keeps the existing `using` constraint behavior, which currently ignores `iface = None` declarations when it collects package instances.

An alternative was to special-case the anonymous form inside `implSymbol`, `dynamicAdaptersGo`, and each helper consumer. That spreads one source-language rule across several functions and still leaves `RewriteInstanceMethods` running earlier against a different naming path. Another alternative was to normalize the AST before dictionary resolution. That would make `ir3` collect anonymous default impls as named package instances and change `using` resolution beyond this fix.

### Normalize the same form in the instance method table

Extract the anonymous-to-named predicate into a shared helper that operates on `ast2.TypeExpr` target and interface values with a lookup of generic interface names. IR3 normalization and `codegen2.BuildInstanceMethodTableAt` both call it.

In `BuildInstanceMethodTableAt`, the lookup covers interface declarations from the package's own `decls` and from the imported `packages`. `collectInstanceEntries` normalizes `(target, iface)` before computing the stem, receiver head, receiver path, and method entries. This makes `RewriteInstanceMethods` rewrite receiver-style calls to the same `MygoIT...` helper that codegen3 emits.

The alternative of deriving the instance table from normalized IR3 declarations was rejected because `BuildInstanceMethodTableAt` also handles imported package metadata and package paths, while converting IR3 declarations back into AST form would duplicate that logic.

### Leave metadata and dynamic consumer generation on their existing path

The metadata generator already reads raw impl declarations through `dynamicMetadataImplInterface` and computes adapter symbols from the concrete first interface argument. Consumer dispatch code is generated from that metadata and already uses the `MygoIT...` adapter names. codegen3 emission must match those names, so normalization belongs in the codegen3 package used for IR lowering and helper generation, leaving the typed source declarations used for metadata unchanged.

## Risks / Trade-offs

- Interface name resolution must match codegen2. If codegen3 detects a different set of generic interfaces than `dynamicNormalizeImpl` and the instance table, the backends can disagree on accepted anonymous impls. Mitigation is to share the predicate and test local, imported, aliased, and non-generic interface cases.
- Inherent generic impls also have `Interface = None` and a `NamedType` target with arguments. The predicate must require a declared generic interface so `impl[A] Box[A]` stays inherent. A dedicated regression test covers that boundary.
- Normalizing before dictionary resolution would change `using` constraint behavior. Placing the pass after `ResolveDictionaryCalls` keeps existing resolution untouched while still covering emission.
- Missing the instance table normalization would leave receiver-style calls pointing at old symbols. Sharing the predicate and adding a generation test that compiles the resolved call handles this risk.
- Cache entries for packages with anonymous default impls will be regenerated because the compiler identity changes. No cache format migration is required.
