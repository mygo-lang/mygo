# bootstrap-ffi-boundary Specification

## Purpose

Defines the behavior of the self-hosted bootstrap compiler (compiler2) at the
Go FFI boundary: struct field access, package-qualified struct literals,
multi-value returns whose elements include package-local type names, and
values of Go named function types.

## Requirements

### Requirement: Bootstrap type-checks member chains on Go-FFI struct fields
When a bootstrap-compiled function accesses a field of a go:`-imported struct
type and then calls a method declared on that field's type, bootstrap
inference SHALL resolve both the field and the method from the imported
package's type surface, and the generated Go SHALL call the method directly
on the field value.

#### Scenario: Chained method call on a Go-FFI field
- **WHEN** a function with a `Ref[http.Request]` parameter evaluates
  `r.Header.Set("X-Test", "1")`
- **THEN** inference SHALL accept the expression, and the generated Go SHALL
  contain a direct method call on the `Header` field value that the Go
  compiler accepts (no undefined helper symbol)

#### Scenario: Field read from a Go-FFI struct
- **WHEN** a function binds `let h = r.Header` with `r: Ref[http.Request]`
- **THEN** the binding SHALL type-check with `h`'s type being the field's Go
  type (`http.Header`), and the generated Go SHALL read the field directly

### Requirement: Bootstrap dispatches method calls on go:-imported interface values
When a bootstrap-compiled function calls a method on a value whose type is a
go:`-imported Go **interface** (for example an `http.ResponseWriter` handler
parameter, an `io.Reader`-typed binding, or an interface reached through an
exported Go type alias), bootstrap SHALL resolve the method from the imported
package's interface method surface and the generated Go SHALL emit a direct
method call on the value (`w.Write(...)`), not a struct field access.
At a Go FFI call boundary, a value of a named imported Go interface type SHALL
also be accepted for a parameter of a different named imported Go interface
type when the source interface's method set satisfies the parameter interface's
method set. Satisfaction SHALL use Go method-set rules, including methods
promoted through embedded interfaces; sharing a name or some methods alone
SHALL NOT make incompatible interfaces assignable.
At any Go FFI call boundary, an argument SHALL be accepted when Go determines
that its Go type is assignable to the parameter type. This includes a
`Ref[T]` argument, representing Go `*T`, when the pointer method set of `T`
implements the target interface. Generated Go SHALL pass the original value
without an unnecessary conversion. Go-specific assignability SHALL NOT
broaden ordinary MyGO unification or make distinct, non-assignable named Go
types compatible. Rejected arguments SHALL retain a useful diagnostic that
identifies the argument location.

#### Scenario: Writing an HTTP response through a ResponseWriter
- **WHEN** a function with an `http.ResponseWriter` parameter `w` evaluates
  `w.Header().Set("Content-Type", "text/plain")`, `w.WriteHeader(200)`, and
  `w.Write(bytes)`
- **THEN** bootstrap inference SHALL accept each expression (no
  `unknown field http.ResponseWriter.Write` error) and the generated Go SHALL
  contain direct `w.Header()`, `w.WriteHeader(...)`, and `w.Write(...)` calls
  that the Go compiler accepts

#### Scenario: Reading through an io.Reader interface
- **WHEN** a function binds `let reader = r.Body` with `r: Ref[http.Request]`
  and then evaluates `reader.Read(buf)` where `reader`'s type resolves to the
  `io.Reader` interface
- **THEN** inference SHALL accept the call and the generated Go SHALL contain a
  direct `reader.Read(...)` call

#### Scenario: Interface method call via an exported type alias
- **WHEN** a go:`-imported package exports a type alias whose target is a Go
  interface (for example `type ResponseFlusher = http.ResponseWriter`), and a
  function receiving a value of the alias type evaluates a method on it
- **THEN** bootstrap SHALL resolve the method from the aliased interface's
  method surface and the generated Go SHALL emit a direct call on the alias-typed
  value

#### Scenario: (T, error) result of an interface method wraps into Result
- **WHEN** a function calls an interface method whose recorded signature returns
  `(T, error)` (for example `io.Reader.Read` returning `(int, error)`) as part of
  an expression
- **THEN** the call SHALL lower through the same boundary `Result[T, error]`
  wrapping already used for struct methods and package functions, and the
  generated Go SHALL call the method and check its returned error

#### Scenario: Passing one named Go interface to another named interface parameter
- **WHEN** a function passes a value of a named imported Go interface type to
  an imported Go function or method parameter of a different named interface
  type, and the source interface's method set contains every method required by
  the parameter interface with matching signatures
- **THEN** bootstrap inference SHALL accept the argument and generated Go SHALL
  pass the value directly

#### Scenario: Interface metadata comes from an imported MyGO signature
- **WHEN** a package imports a MyGO function whose exported signature contains
  a named Go interface from a `go:` import that the caller does not import
  directly (for example, `Result[io.ReadCloser, Error]`), destructures that
  result, and passes the bound interface value to a compatible Go interface
  parameter
- **THEN** bootstrap SHALL preserve the interface's canonical Go import path,
  load its method-set metadata through the imported MyGO dependency graph, and
  accept the call when the method set satisfies the target interface

#### Scenario: Embedded interface methods satisfy a parameter interface
- **WHEN** a source Go interface embeds another interface that declares a
  required method, and a value of the source interface is passed to a named
  interface parameter requiring that method
- **THEN** bootstrap inference SHALL include the promoted method in the source
  method set, accept the argument when all parameter methods are satisfied,
  and generate a direct argument pass

#### Scenario: Interface argument is rejected when a required method is missing
- **WHEN** a value of a named Go interface type is passed to a named interface
  parameter whose method set includes a method absent from the source interface
- **THEN** bootstrap inference SHALL reject the call with a type mismatch
  identifying the incompatible argument, even if the source and parameter
  interfaces have related names or share some methods

#### Scenario: Interface argument is rejected when it is not assignable
- **WHEN** a value of a named Go interface type is passed to a named interface
  parameter and Go determines that the source type is not assignable to the
  parameter type
- **THEN** bootstrap inference SHALL reject the call with a type mismatch
  identifying the incompatible argument, even if the source and parameter
  interfaces have related names or share some methods

#### Scenario: Pointer to a Go type implements an interface parameter
- **WHEN** a Go FFI function or method expects a named interface parameter and
  the caller supplies `Ref[T]` for a Go named type `T` whose pointer method set
  implements that interface
- **THEN** bootstrap SHALL accept the call according to Go assignability and
  generated Go SHALL pass the `*T` value directly

#### Scenario: Pointer method set is required for interface assignment
- **WHEN** a caller supplies `Ref[T]` for a Go named type `T` whose pointer
  method set does not implement the target interface
- **THEN** bootstrap SHALL reject the call with a type mismatch identifying
  the argument

#### Scenario: Incompatible named Go types remain rejected
- **WHEN** a Go FFI call receives a named Go value that Go does not consider
  assignable to the corresponding parameter, despite matching underlying
  representation
- **THEN** bootstrap SHALL reject the call and SHALL NOT treat the values as
  compatible merely because their underlying shapes match

### Requirement: Bootstrap preserves raw multi-value returns with package-local result types
When a tuple destructuring binding (`let (a, b) = call()`) targets a Go FFI
call whose result list contains a type name defined inside the imported
package, bootstrap SHALL still lower the binding to Go's native multi-value
assignment (`a, b := call()`) rather than falling back to an anonymous tuple
value, and each bound name SHALL receive its result element type.

#### Scenario: Tuple binding of context.WithTimeout
- **WHEN** a function evaluates
  `let (ctx, cancel) = context.WithTimeout(context.Background(), dur)` where
  the Go signature results are `(context.Context, CancelFunc)` and
  `CancelFunc` is a package-local type of `go:context`
- **THEN** the generated Go SHALL contain `ctx, cancel :=
  context.WithTimeout(...)` and both names SHALL type-check at their Go result
  types

### Requirement: Values of Go named function types are callable
When a value's type is a Go named type whose underlying type is a function
signature (for example `context.CancelFunc`), bootstrap inference SHALL treat
the value as callable with the signature's parameters and results, and the
generated Go SHALL emit a direct call of the value.

#### Scenario: Calling a CancelFunc value
- **WHEN** a bootstrap-compiled function binds `cancel` from a `go:context`
  call result typed `CancelFunc`, assigns it to a `let` binding of that type,
  and then evaluates `cancel()`
- **THEN** inference SHALL accept the call (no
  `cannot unify ... with function type` error) and the generated Go SHALL
  contain the direct invocation `cancel()`

### Requirement: Go FFI unit/error results unify with Result unit values
Bootstrap SHALL represent a Go FFI result consisting of a lone `error`, or a
`(struct{}, error)` pair, as `Result[(), Error]` so either shape unifies with
the MyGO unit-result type.

#### Scenario: Unifying a lone error result
- **WHEN** a Go FFI call returns only `error` and is used where
  `Result[(), Error]` is expected
- **THEN** inference SHALL unify the call result with `Result[(), Error]`,
  preserving the existing success and error behavior

#### Scenario: Unifying a struct{} and error result
- **WHEN** a Go FFI call returns `(struct{}, error)` and is used where
  `Result[(), Error]` is expected
- **THEN** inference SHALL treat the successful `struct{}` payload as MyGO
  unit and unify the call result with `Result[(), Error]`

#### Scenario: Unit payload patterns match Result success values
- **WHEN** a switch matches `Ok(())` against a Go FFI call whose lone `error`
  result is represented as `Result[(), Error]`
- **THEN** inference SHALL treat the empty tuple pattern as the unit pattern
  for the `Ok` payload, and generated Go SHALL compile

### Requirement: Go callback error results interoperate with Result-returning MyGO functions
When a Go FFI function parameter has a function signature returning either a
lone `error` or `(struct{}, error)`, bootstrap SHALL accept a MyGO callback
with a corresponding `Result[(), Error]` return when its other parameter and
result types match. Generated Go SHALL adapt the callback to the required Go
return arity and propagate `Ok(())` as nil error and `Err(e)` as the Go error
result.

#### Scenario: Passing Result callback to a lone-error Go callback type
- **WHEN** a MyGO callback returning `Result[(), Error]` is passed to a Go
  function parameter of type `func(...) error`
- **THEN** inference SHALL accept the compatible signature and generated Go
  SHALL adapt the callback so `Ok(())` returns nil and `Err(e)` returns `e`

#### Scenario: Passing Result callback to a unit-and-error Go callback type
- **WHEN** a MyGO callback returning `Result[(), Error]` is passed to a Go
  function parameter of type `func(...) (struct{}, error)`
- **THEN** inference SHALL accept the compatible signature and generated Go
  SHALL adapt the callback so `Ok(())` returns `(struct{}{}, nil)` and
  `Err(e)` returns `(struct{}{}, e)`

#### Scenario: Rejecting an incompatible callback signature
- **WHEN** a MyGO callback passed to a Go named function type differs in
  arity or in a non-unit parameter or result type
- **THEN** bootstrap inference SHALL reject the argument with a type mismatch

### Requirement: Qualified Go-FFI struct literals keep their package qualifier
When a struct literal names a type from a go:`-imported package using its
qualified source spelling, bootstrap codegen SHALL emit the qualified Go
composite literal so the generated code remains valid Go.

#### Scenario: Empty qualified struct literal
- **WHEN** a function binds `let client = http.Client { }`
- **THEN** the generated Go SHALL contain `http.Client{}` (not a bare
  `Client{}`)

#### Scenario: Qualified struct literal with a field
- **WHEN** a function binds `let client = http.Client { Timeout: time.Second }`
- **THEN** the generated Go SHALL contain `http.Client{Timeout: time.Second}`
  and SHALL type-check against the Go package

### Requirement: Bootstrap wraps lone-error Go FFI results into Result[(), error]
When a bootstrap-compiled function calls a go:`-imported Go function or method whose recorded signature returns only a trailing `error` (a single result of type `error`, for example `func Foo() error` or a `Flush() error` method), the call SHALL be decoded at the boundary into `Result[(), error]`: the generated Go SHALL produce `Ok` with a unit payload when the call returns `nil` and `Err` with the yielded error value when it returns non-nil. The empty tuple `()` is the unit payload; in generated Go it SHALL be represented as `struct{}` inside the generic `Result` type (for example `Ok[struct{}, error](struct{}{})`).

For a Go FFI signature `(T, error)`, the call SHALL be exposed as `Result[T, error]`. For a signature `(T1, T2, ..., Tn, error)` with at least two non-error results, the call SHALL be exposed as `Result[(T1, T2, ..., Tn), error]`, with the successful values represented as one MyGO tuple payload. In each case, generated Go SHALL evaluate the Go call once, check the trailing error, and construct `Ok` with the complete success payload or `Err` with the error.

An explicit tuple destructuring binding on a Go FFI call SHALL preserve the raw Go multi-return values, including a trailing error, and SHALL require the pattern arity to equal the Go signature result count. A two-result `(T, bool)` signature SHALL continue to map to `Option[T]` for ordinary expression use. In statement position, a discarded error-bearing FFI call SHALL remain a raw Go call with its results discarded.

#### Scenario: Package function returning a lone error
- **WHEN** a function evaluates `os.Chdir(dir)` where `os.Chdir` has the Go
  signature `func Chdir(dir string) error`
- **THEN** the call SHALL type-check as `Result[(), error]`, and the generated
  Go SHALL invoke `os.Chdir(dir)`, check its returned error, and emit `Ok`
  with a unit (`struct{}{}`) payload when the error is `nil` or `Err` with the
  error value otherwise

#### Scenario: Method returning a lone error on an imported Go type
- **WHEN** a function calls a method whose Go signature returns only `error`
  (for example a `Flush() error` or `Close() error` method on an imported Go
  type receiver) in an expression
- **THEN** the call SHALL lower through the same boundary `Result[(), error]`
  wrapping used for package functions, and the generated Go SHALL call the
  method and branch on its returned error to produce `Ok(())` or `Err(e)`

#### Scenario: Two-result value and error call
- **WHEN** a function uses a Go FFI call with signature `(T, error)` as an ordinary expression
- **THEN** inference SHALL expose the call as `Result[T, Error]`, and generated Go SHALL evaluate it once and wrap its value or error in `Ok` or `Err`

#### Scenario: Multiple success values followed by error
- **WHEN** a function uses a Go FFI call with signature `(T1, T2, ..., Tn, error)` where `n >= 2` as an ordinary expression
- **THEN** inference SHALL expose it as `Result[(T1, T2, ..., Tn), Error]`, and generated Go SHALL evaluate it once, check the trailing error, and wrap all success values together as the tuple payload of `Ok` or wrap the error as `Err`

#### Scenario: Explicit tuple binding preserves raw multi-return values
- **WHEN** a function binds `let (a, b, err) = goCall()` and the Go signature returns `(A, B, error)`
- **THEN** generated Go SHALL preserve the native multi-assignment `a, b, err := goCall()` and inference SHALL assign each binding its corresponding Go result type

#### Scenario: Tuple binding arity mismatch is diagnosed
- **WHEN** a tuple destructuring pattern for a Go FFI multi-return call has a different number of entries than the Go signature's result count
- **THEN** compilation SHALL report a tuple binding result-count mismatch

#### Scenario: Two-result value and bool remains Option
- **WHEN** a function uses a Go FFI call with signature `(T, bool)` as an ordinary expression
- **THEN** inference SHALL continue to expose it as `Option[T]` without treating the boolean as an error

#### Scenario: Discarding an error-bearing result in statement position
- **WHEN** an error-bearing Go FFI call is used solely as a statement
- **THEN** generated Go SHALL emit the raw call as a statement and discard its returned values without constructing an unused `Result`

#### Scenario: Discarding the lone-error Result in statement position
- **WHEN** a lone-error Go FFI call is used solely for its side effect (for
  example `os.Chdir(dir)` as a statement)
- **THEN** the generated Go SHALL emit the raw call as a statement and discard
  its `error` return, rather than building a `Result` value that Go would
  reject as unused

### Requirement: Bootstrap imports exported package-level Go variables
When a bootstrap-compiled program selects an exported package-level `var`
through a `go:`-imported package (for example `gorm.ErrRecordNotFound` from
`go:gorm.io/gorm`, or `os.ErrNotExist` from `go:os`), bootstrap SHALL treat the
selector as a value of the variable's declared Go type, exactly as it already
does for an exported package-level `const`. A package that exports error
values as `var`s rather than `const`s SHALL be fully usable at this boundary.

#### Scenario: Selecting a GORM sentinel error variable
- **WHEN** a function evaluates `gorm.ErrRecordNotFound` where `gorm` is a
  `go:gorm.io/gorm` import
- **THEN** inference SHALL accept the selector and bind the expression to the
  variable's declared type (`error`), and the generated Go SHALL reference
  `gorm.ErrRecordNotFound` directly (no `unknown Go package member` error)

#### Scenario: Variable and constant selectors agree
- **WHEN** a function selects an exported package-level `var` and an exported
  package-level `const` from the same `go:`-imported package
- **THEN** both SHALL type-check as values of their respective declared types,
  with no behavioral difference between the two at this boundary

### Requirement: Bootstrap resolves embedded members with Go promotion semantics
When a struct declares an embedded type via the `embed` marker, bootstrap
inference SHALL make the embedded type's exported members reachable on the
embedding struct exactly as Go does, for both MyGO and `go:`-imported embedded
types, and at any nesting depth.

An embedded type SHALL be reachable by two distinct paths, and both SHALL
type-check and agree on types:

1. **Promoted access** — an exported member of an embedded type is reachable
   directly on the embedding value (`b.F1`), transitively through any number of
   embedding levels, and across MyGO/Go embedding boundaries in either
   combination.
2. **Qualified access** — the embedded field itself is addressable by the
   embedded type's name (`b.A`, and for a Go embed `u.Model`), so its members
   can be reached through the explicit path (`b.A.F1`).

Promotion SHALL cover exported **fields and methods** alike. Only members Go
itself promotes are in scope; unexported members remain invisible across the
package boundary.

When a member name is reachable at more than one depth, bootstrap SHALL adopt
Go's resolution rules:

- The shallowest reachable member wins.
- A member declared directly on the embedding struct wins over any promoted
  member of the same name.
- Ties at the same depth that originate from different embedded types SHALL be
  reported as an ambiguous selector rather than resolved arbitrarily.
- The qualified path (`b.A.F1`) is always unambiguous and never participates
  in ambiguity.

Generated Go SHALL read both paths as direct selectors so the Go compiler
applies its own promotion rules.

#### Scenario: Reading a field promoted from an embedded GORM model
- **WHEN** a function with a `User` parameter, where `struct User` contains
  `embed gorm.Model`, evaluates `u.ID` or `u.CreatedAt`
- **THEN** inference SHALL accept the selector and bind it to the embedded
  type's field type (an integer identifier and a timestamp respectively)
  rather than reporting `unknown field User.ID`, and the generated Go SHALL
  contain the direct selector expression `u.ID` / `u.CreatedAt`

#### Scenario: Reaching an embedded field by its type name
- **WHEN** a function with a `B` parameter, where `struct B` contains
  `embed A` and `struct A` declares `F1: Int`, evaluates `b.A` or `b.A.F1`
- **THEN** inference SHALL bind `b.A` to the embedded type `A` and `b.A.F1` to
  `A`'s declared field type, and the generated Go SHALL contain the direct
  selector expressions `b.A` / `b.A.F1`

#### Scenario: Multi-level promotion across MyGO embeds
- **WHEN** `struct A` declares `F1: Int`, `struct B` contains `embed A`, and
  `struct C` contains `embed B`, so that embedding reaches `F1` at depth two
- **THEN** `c.F1` SHALL type-check at the field's own declared type

#### Scenario: Multi-level promotion across a Go embed
- **WHEN** a MyGO struct embeds a `go:`-imported struct whose own underlying
  struct embeds a further struct, so that a field sits two levels down
- **THEN** the field SHALL be reachable directly on the MyGO struct value at
  its own declared type

#### Scenario: Promotion through a mixed MyGO and Go embed chain
- **WHEN** a MyGO struct embeds another MyGO struct which embeds a
  `go:`-imported struct (or the reverse ordering), so that a member sits two or
  more levels down across the FFI boundary
- **THEN** that member SHALL be reachable directly on the outermost MyGO value
  at its own declared type

#### Scenario: Promoted method call on an embedded Go type
- **WHEN** a function with a `User` parameter, where `struct User` contains
  `embed gorm.Model`, calls a method exported by `gorm.Model` on `u`
- **THEN** inference SHALL resolve the method on the `User` receiver and bind
  its result to the method's declared result type, and the generated Go SHALL
  contain a direct method call on the value

#### Scenario: Shallowest member wins at greater depth
- **WHEN** an outer struct declares a member with the same name as a member
  reachable through its embedded type, and also embeds a second type that
  contributes that name at a shallower depth
- **THEN** the shallower member SHALL be selected, matching Go's
  shallowest-wins rule

#### Scenario: Ambiguous promotion at equal depth
- **WHEN** a struct embeds two types that both contribute a member of the same
  name at the same depth, and the name is not declared on the struct itself
- **THEN** inference SHALL fail with an ambiguous selector error naming the
  member, rather than silently picking one of the two

#### Scenario: Own fields remain unaffected
- **WHEN** a function selects a field declared directly on the MyGO struct
  that also embeds a type contributing the same name
- **THEN** that field SHALL continue to resolve at its own declared type, as it
  did prior to embedding, and the generated Go SHALL contain the same direct
  selector

#### Scenario: Bare imported Go struct members still resolve
- **WHEN** a function selects a field or calls a method directly on a value of
  a `go:`-imported struct type, without any MyGO struct embedding it
- **THEN** that member SHALL continue to resolve as before, confirming the
  promotion work did not change the pre-existing path

### Requirement: Named Go types retain imported package identity across FFI boundaries
Inference SHALL treat references to the same named Go type from an imported Go package as the same type across Go signatures, MyGO package signatures, and callback values, while keeping distinct named Go types distinct.

#### Scenario: Callback passes a named Go type to a MyGO package method
- **WHEN** a callback parameter uses `Ref[mail.Message]` from a `go:net/mail` import and passes its dereferenced value to a MyGO package method expecting `mail.Message` from the same import
- **THEN** inference SHALL accept the call because both signatures refer to the same Go named type

#### Scenario: Distinct Go named types remain incompatible
- **WHEN** a value of one imported named Go type is passed where a different named Go type is required, even if both have identical underlying representations
- **THEN** inference SHALL report a type mismatch

### Requirement: External test files omit unused prelude imports
Bootstrap SHALL include the prelude import in an external test file only when
the generated file references a prelude-provided declaration or helper.

#### Scenario: External test packages avoid unused prelude imports
- **WHEN** bootstrap generates a Go file for an external MyGO test package
  whose code does not use any prelude-provided name
- **THEN** the generated file SHALL NOT contain an unused prelude import and
  the external test package SHALL compile

#### Scenario: External test file uses a prelude helper
- **WHEN** an external MyGO test file uses a prelude-provided helper
- **THEN** its generated Go file SHALL include the prelude import and compile

### Requirement: Static inherent methods on imported MyGO types use mangled helpers
When a function calls a static inherent method on a type imported from another
MyGO package, bootstrap code generation SHALL call that package's mangled
helper qualified by the import alias.

#### Scenario: Static inherent method on an imported MyGO type
- **WHEN** a function calls `backends.SendPulseBackend.New(...)` for a type
  imported from another MyGO package
- **THEN** code generation SHALL emit the corresponding helper call, such as
  `backends.MygoIN16SendPulseBackendM3New(...)`, rather than a Go selector on
  the type, and the generated Go SHALL compile
- **AND** ordinary Go package functions and FFI selectors SHALL retain their
  existing call behavior when no imported MyGO inherent method matches

### Requirement: Bootstrap preserves anonymous Go interface types from FFI signatures
When a Go FFI signature contains a non-empty anonymous interface type,
bootstrap SHALL recognize the complete `interface{...}` type before resolving
package-qualified names. It SHALL preserve the interface's Go identity and
complete method set, including methods promoted from embedded named interfaces.
The empty `interface{}` type SHALL continue to map to `Any`.

#### Scenario: Anonymous interface returned by a Go function
- **WHEN** an imported Go function returns
  `interface { renderer.Option; html.Option }` and the MyGO source binds or
  passes that result
- **THEN** bootstrap SHALL treat the result as an anonymous Go interface, not as
  a package name containing `interface{...}`, and SHALL preserve both embedded
  interface method sets

#### Scenario: Anonymous interface nested in another signature type
- **WHEN** an FFI parameter or result contains an anonymous interface inside a
  slice, map, pointer, channel, or function signature
- **THEN** bootstrap SHALL recognize the anonymous interface at its nested
  position instead of splitting it as a qualified type name

#### Scenario: Empty interface remains Any
- **WHEN** an FFI signature contains `interface{}`
- **THEN** bootstrap SHALL continue to represent it as `Any` with the existing
  behavior

### Requirement: Anonymous Go interface arguments use Go assignability
At a Go FFI call boundary, a value whose inferred type is an anonymous Go
interface SHALL be accepted for a parameter interface when Go determines that
the value's type is assignable to the parameter type. This SHALL include
assignability established by embedded interfaces and the pointer method set of
`Ref[T]`. The generated Go SHALL pass the original value without an unnecessary
conversion or helper call. Ordinary MyGO unification SHALL NOT be broadened by
this check.

#### Scenario: Passing an anonymous embedded interface to a named interface parameter
- **WHEN** a function passes the result of a Go call returning
  `interface { renderer.Option; html.Option }` to a variadic parameter of type
  `...renderer.Option`
- **THEN** bootstrap inference SHALL accept the argument and generated Go SHALL
  pass the returned value directly

#### Scenario: Pointer method set satisfies an anonymous-interface-derived parameter
- **WHEN** `Ref[T]` represents Go `*T`, `T`'s pointer method set implements the
  target interface, and the value is used at a Go FFI boundary
- **THEN** bootstrap SHALL accept the argument according to Go assignability and
  emit a direct argument pass

#### Scenario: Missing or mismatched method is rejected
- **WHEN** an anonymous interface value is passed to a parameter interface that
  requires a method the source interface does not contain, or contains it with a
  different signature
- **THEN** bootstrap SHALL reject the call with a type-mismatch diagnostic that
  identifies the argument and retains the anonymous source type in the
  diagnostic

### Requirement: Bootstrap does not reinterpret other anonymous Go types as qualified names
When a Go FFI signature contains an anonymous struct or another anonymous
composite type that is not already modeled, bootstrap SHALL classify it as an
anonymous Go type rather than as a package-qualified name. Operations that are
not supported for that anonymous type SHALL fail with a diagnostic naming the
type; they SHALL NOT be silently accepted through a fabricated package path.

#### Scenario: Anonymous struct in a Go signature
- **WHEN** an imported Go function returns `struct { Value int }`
- **THEN** bootstrap SHALL not split the type at its internal dot or fabricate a
  package qualifier, and any unsupported operation on the value SHALL report the
  anonymous struct type

#### Scenario: Existing named Go types are unchanged
- **WHEN** an FFI signature contains a named imported type such as
  `renderer.Option` or `time.Time`
- **THEN** bootstrap SHALL continue to resolve it to its canonical Go package
  path and preserve existing unification and assignability behavior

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
