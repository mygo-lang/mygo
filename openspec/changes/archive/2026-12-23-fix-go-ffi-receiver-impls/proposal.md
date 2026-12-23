# Proposal

## Why

A MyGO package can declare an inherent `impl` on a Go FFI imported type, for example:

```mygo
impl http.Client
  func New(timeout: time.Duration) -> http.Client
    http.Client {
      Timeout: timeout * time.Second,
      Jar: Zero(),
      CheckRedirect: Zero(),
      Transport: Zero(),
    }
  end
end
```

On the current compiler, this fails before Go builds the package. `http.Client.New(...)` is lowered to `http.Client__New__Ctor(...)` because both code generation backends treat the three-part selector as an imported enum variant constructor, even though the only registered definition is the generated impl helper `MygoIN11http_ClientM3New(...)`. Struct-literal fields whose Go type is a function returning `error` also fail: `CheckRedirect: Zero()` renders `Zero[func(*http.Request, []*http.Request) Result[struct{}, error]]()`, which Go rejects for a field of type `func(*http.Request, []*http.Request) error`. Callback boundary adaptation currently covers function arguments; Go FFI struct-literal fields have none. These gaps block a common pattern in Go-backed MyGO code: declaring a static constructor with `impl` on an imported Go type and constructing that type in the same `impl`.

## What Changes

- Make enum-variant constructor lowering depend on verified MyGO enum ownership instead of selector shape or env-entry existence in both codegen2 and codegen3, so static impl methods on Go FFI receiver types lower to their generated impl helpers.
- Support static impl method calls on Go FFI receiver types through the existing impl-helper path in both backends, preserving ordinary Go FFI selectors and real enum constructors.
- Extend Go FFI callback boundary adaptation to Go FFI struct-literal fields. Values with MyGO `Result`-returning callback types adapt to the field's raw Go callback signature (lone `error` and `(struct{}, error)` shapes), `Zero()` and other zero callback values keep nil function semantics in Go, and already-native Go callbacks pass through unchanged.
- Add compiler and generated-program regression coverage using an `impl http.Client` style fixture on both backends, including runtime checks for callback success and error paths.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `bootstrap-ffi-boundary`: Require static impl methods on Go FFI receiver types to use generated impl helpers and Go callback error results to interoperate in Go FFI struct-literal fields.
- `bootstrap-codegen3`: Require codegen3 to generate the same Go FFI receiver impl calls and callback field adaptations as codegen2.

## Impact

Affected areas are `internal/mygo/typeinference2/env.mygo`, `internal/mygo/codegen2/translate_ast.mygo` and shared FFI helpers, `internal/mygo/codegen3/enum_ctors.mygo`, codegen3 static impl call lowering in `codegen3/impl.mygo` or `ir3`, and their regression tests. No language syntax, CLI flag, metadata schema, or generated Go for unaffected programs changes.
