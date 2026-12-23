# Spec Delta

## ADDED Requirements

### Requirement: Static impl methods on Go FFI receiver types use mangled helpers

When a package declares an `impl` whose target is a Go FFI imported type and calls a static method on that type using its qualified spelling (for example `impl http.Client { func New(timeout: time.Duration) -> http.Client ... }` called as `http.Client.New(...)`), bootstrap inference and code generation SHALL lower the call to the generated impl helper (for example `MygoIN11http_ClientM3New(...)`) rather than an imported enum variant constructor. The same lowering SHALL apply to typeclass impl methods on Go FFI receiver types. Real imported MyGO enum variant constructors SHALL continue to lower to their constructor functions, and ordinary Go FFI selectors SHALL remain unchanged.

#### Scenario: Static inherent method on a Go FFI receiver compiles
- **WHEN** a package declares `impl http.Client` with a static method `New(...) -> http.Client` and calls `http.Client.New(...)`
- **THEN** generated Go SHALL call the mangled impl helper `MygoIN11http_ClientM3New(...)` and the package SHALL compile, rather than emitting `http.Client__New__Ctor`

#### Scenario: Real imported enum variant constructors remain constructors
- **WHEN** a package calls `alias.Enum.Variant(...)` for an enum declared in another MyGO package
- **THEN** generated Go SHALL call that package's variant constructor function as before

#### Scenario: Ordinary Go FFI selectors remain unchanged
- **WHEN** a package calls a Go method on a Go FFI package value or accesses a Go FFI struct field
- **THEN** generated Go SHALL retain the ordinary Go selector or method call

### Requirement: Go callback error results interoperate in Go FFI struct literal fields

When a Go FFI struct field has a Go function type whose result includes a trailing `error` (for example `http.Client.CheckRedirect func(*http.Request, []*http.Request) error`), bootstrap inference SHALL expose the field type using the established callback `Result` boundary mapping, and generated Go SHALL assign a value compatible with the raw Go callback type. A `Zero()` or nil MyGO callback SHALL produce the raw Go callback zero value (nil) without wrapping. A non-nil MyGO callback returning `Result[(), Error]` SHALL be adapted so `Ok(())` yields nil and `Err(e)` yields the Go error for both lone-error and `(struct{}, error)` Go callback shapes. A native Go callback value already of the field's Go callback type SHALL pass through unchanged.

#### Scenario: Zero callback field keeps nil semantics
- **WHEN** a package constructs a Go FFI struct literal with `CheckRedirect: Zero()` (or another callback field set to `Zero()`)
- **THEN** generated Go SHALL emit a zero value of the raw Go callback field type and the resulting field SHALL be nil

#### Scenario: Result callback adapts to a lone-error field
- **WHEN** a package assigns a MyGO callback returning `Result[(), Error]` to a Go FFI struct field typed `func(...) error`
- **THEN** generated Go SHALL wrap the callback so `Ok(())` returns nil and `Err(e)` returns `e`

#### Scenario: Result callback adapts to a struct-and-error field
- **WHEN** a Go FFI struct field has type `func(...) (struct{}, error)` and receives a MyGO callback returning `Result[(), Error]`
- **THEN** generated Go SHALL wrap the callback so `Ok(())` returns `(struct{}{}, nil)` and `Err(e)` returns `(struct{}{}, e)`

#### Scenario: Native Go callback passes through
- **WHEN** a value already typed as the field's Go callback type is assigned to a Go FFI struct field
- **THEN** generated Go SHALL assign it without an extra adapter
