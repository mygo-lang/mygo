# Tasks

## 1. Fixture and failing parity coverage

- [x] 1.1 Add a compiler fixture with `Show` in `contracts`, `impl WidgetShow: contracts.Show[Widget]` in `backend`, and a consumer that boxes a `Widget` as `contracts.Show` and calls `Show()`. Run it through codegen2 and codegen3; verify codegen2 succeeds while codegen3 currently reports undefined `NewMygoDynamicShow`, dispatch, or adapter symbols, and capture the expected runtime result.
- [x] 1.2 Extend the fixture with a supported generic interface method and an adapter-unsupported dynamic method shape; add parity tests for both backends and verify the tests fail on the current codegen3 implementation for the named reasons.

## 2. Producer adapters in codegen3

- [x] 2.1 Update codegen3 dynamic adapter emission to derive the erased payload and hidden parameter from the interface's first type argument, match codegen2 adapter and helper symbol names, and skip only impls or methods the adapter ABI cannot express. Verify emitted adapter names and helper calls match codegen2 for non-generic and supported generic impls.
- [x] 2.2 Verify codegen3 producer output contains the expected `MygoDynamicAdapter...` functions and compiles; add unit coverage for supported and unsupported adapter shapes and confirm unsupported cases keep codegen2 diagnostics.

## 3. Consumer dynamic API and boxing lowering

- [x] 3.1 Emit the consumer-side dynamic API for codegen3 packages from dependency metadata (interface alias, constructor wrappers, dispatch functions, and imports), and include it in codegen3 output, cache entries, manifests, and overlays without writing beside `.mygo` sources. Verify the cross-package fixture defines the names used by inference and matches codegen2's generated API.
- [x] 3.2 Lower `DynamicBoxExpr` in codegen3 through the generated constructor wrapper (or a package-qualified interface constructor fallback), with exact imports and no unqualified undefined symbols. Verify cross-package boxing builds with `--codegen3 build`.
- [x] 3.3 Lower dynamic interface method calls through the generated dispatch functions with the receiver argument and explicit generic method type arguments. Verify generated Go compiles and runtime dispatch matches codegen2 for boxing and method calls.
- [x] 3.4 Make the generated dynamic API participate in cache keys, manifest, and provenance/diagnostics rules; verify cold and warm codegen3 builds produce identical generated Go, dependency metadata changes invalidate the consumer, and no metadata or dynamic API file is written under the source tree.

## 4. Integration verification and docs

- [x] 4.1 Run end-to-end differential and runtime tests for cross-package dynamic boxing and dispatch on codegen2 and codegen3, including `mygo --codegen3 build` and the codegen3 test command. Verify both backends return the same results and build output.
- [x] 4.2 Update `docs/compiler/dynamic-typeclass-values.md` and `HISTORY.md` for the completed codegen3 dynamic dispatch behavior, regenerate checked-in generated files if compiler MyGO sources changed, and run the affected compiler/codegen suites; record the commands and results.
