# Spec Delta

## MODIFIED Requirements

### Requirement: FFI and dynamic dispatch remain functional

codegen3 SHALL generate the adapters required by Go FFI calls and dynamic-typeclass dispatch for canonical representations. Go `error` results SHALL map to `Result` variants, and dynamic wrappers SHALL continue to dispatch to the selected implementation.

#### Scenario: Go error becomes Err
- **WHEN** a generated FFI call receives a non-nil Go error
- **THEN** the MyGO-visible result is `Err` carrying that error

#### Scenario: Dynamic implementation is selected
- **WHEN** a dynamic typeclass value wraps a concrete implementation and a method is invoked
- **THEN** the generated dispatch calls the wrapped implementation

#### Scenario: Go FFI receiver impl call uses its mangled helper
- **WHEN** codegen3 compiles a package that declares and calls a static impl method on a Go FFI receiver type (for example `http.Client.New(...)`)
- **THEN** generated Go SHALL call the mangled impl helper (`MygoIN11http_ClientM3New(...)`) and the package SHALL build

#### Scenario: Go FFI callback struct field is adapted
- **WHEN** codegen3 compiles a Go FFI struct literal that assigns `Zero()` or a `Result`-returning callback to a Go callback field (for example `http.Client { CheckRedirect: ... }`)
- **THEN** generated Go SHALL use the raw Go callback field type, preserve nil for zero values, wrap non-zero MyGO callbacks through the error boundary, and build
