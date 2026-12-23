# Tasks

## 1. Reproduce and isolate

- [ ] 1.1 Add a focused fixture with a Go FFI struct having a `func(...) error` callback field and a MyGO `impl` on a Go FFI type declaring a static method returning that type, then run it through codegen2 and codegen3 and record both failures (`http.Client__New__Ctor` and the callback field type mismatch). Verify the fixture fails for these exact symptoms before any fix.
- [ ] 1.2 Add failing compiler tests for both backends that assert the expected generated helper call and callback field type; verify they fail on the current implementation and describe the intended behavior.

## 2. Enum ownership and impl helper lowering

- [ ] 2.1 In codegen2, make imported enum variant constructor recognition depend on verified MyGO enum ownership instead of any `alias.Enum.Variant` env entry, and ensure a static impl method on a Go FFI receiver lowers to its mangled impl helper. Verify existing enum constructor tests pass and the new Go FFI receiver fixture emits `MygoIN11http_ClientM3New(...)`.
- [ ] 2.2 In codegen3, make enum constructor recognition require a declared enum in the aliased MyGO package instead of a matching result type, and extend static impl call lowering for qualified Go FFI receiver types. Verify codegen3 enum tests pass and the new fixture emits the mangled impl helper, not `http.Client__New__Ctor`.
- [ ] 2.3 Confirm ordinary Go FFI selectors, Go method calls, local enum constructors, and imported MyGO enum variant constructors retain their current lowering. Verify via focused codegen2 and codegen3 tests plus the existing enum suites.

## 3. Go FFI callback struct literal fields

- [ ] 3.1 Extend codegen2 struct literal field emission for Go FFI structs so non-zero MyGO callbacks returning `Result[(), Error]` adapt to raw Go callback fields of shape `func(...) error` and `func(...) (struct{}, error)`, while native Go callbacks pass through. Verify generated Go compiles and runtime callbacks propagate `Ok` and `Err` correctly.
- [ ] 3.2 Preserve nil and zero semantics for `Zero()` callback fields by emitting the raw Go function zero value; verify a generated `http.Client.CheckRedirect`-style field is nil and compiles.
- [ ] 3.3 Apply the same callback field adaptation in codegen3; verify codegen3 builds and runs the fixture with results matching codegen2.

## 4. Integration verification and docs

- [ ] 4.1 Add an end-to-end compiler regression mirroring the `impl http.Client` failure using a Go FFI type and callback field; verify `go build` and runtime behavior on both backends.
- [ ] 4.2 Run the affected suites (`go test ./internal/mygo/typeinference2 ./internal/mygo/codegen2 ./internal/mygo/codegen3 ./internal/mygo/compiler`), regenerate checked-in generated Go for changed compiler sources, and record results. Update `docs/compiler/ffi.md` and `HISTORY.md` if the behavior description or change log requires it, and verify the documented statements match the results.
