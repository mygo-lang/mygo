# Spec Delta

## ADDED Requirements

### Requirement: Cross-package dynamic typeclass boxing and dispatch

codegen3 SHALL generate complete Go for dynamic typeclass values whose interface, implementation, and consuming package are in different MyGO packages. Producer packages SHALL emit the same dynamic adapter functions and symbols as codegen2 using the interface's first type argument as the dynamic target and the shared adapter ABI. Consumer packages SHALL emit the dynamic typeclass API (interface alias, implementation constructor wrappers, and method dispatch functions) from dependency metadata, include it in codegen3 output and cache entries, and lower dynamic boxing and dynamic method calls to that API with exact imports and generic method type arguments. Generated code SHALL build with the Go toolchain and dispatch to the selected implementation with the same observable results as codegen2.

#### Scenario: Cross-package dynamic boxing builds and dispatches
- **WHEN** codegen3 compiles a clean multi-package module with interface `Show` in `contracts`, `impl WidgetShow: contracts.Show[Widget]` in `backend`, and a consumer that boxes a `Widget` as `contracts.Show` and calls `Show()` on it
- **THEN** `mygo --codegen3 build` succeeds, generated Go contains the consumer constructor and dispatch calls plus the producer adapter referenced by dispatch, and running the program produces the codegen2 result

#### Scenario: Producer adapter names match codegen2
- **WHEN** a backend package declares an implementation whose interface is imported under an alias
- **THEN** codegen3 emits the same adapter symbol names and helper references as codegen2, so generated consumer dispatch references resolve

#### Scenario: Generic dynamic methods dispatch with type arguments
- **WHEN** a dynamically dispatched interface method has its own type parameters supported by the adapter ABI and a generic impl is packaged
- **THEN** codegen3 emits adapter and call-site type arguments consistent with codegen2 and generated Go builds and runs

#### Scenario: Warm codegen3 build preserves dynamic dispatch
- **WHEN** a warm codegen3 build reuses cached dependency entries and re-infers a consumer that dynamically boxes and dispatches a dependency implementation
- **THEN** generated Go matches a cold build and includes the consumer dynamic API and producer adapter references

#### Scenario: Unsupported dynamic method shapes remain diagnosed
- **WHEN** an interface method cannot be exposed by the dynamic adapter ABI (for example a callback containing the hidden type)
- **THEN** codegen3 reports the same unsupported-method behavior as codegen2 and does not emit invalid Go
