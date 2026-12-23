# Spec Delta

## MODIFIED Requirements

### Requirement: Package a value with its typeclass evidence
The compiler SHALL package a concrete value of type `T` together with the selected implementation of dynamic interface `I` when an explicit `as I` conversion is used or a supported expression has expected type `I`. Packaging SHALL require exactly one compatible implementation and available constructor metadata, and SHALL preserve the association between the payload and its evidence. Constructor metadata emitted for a dependency in the same build SHALL satisfy this requirement regardless of package order, sync order, or backend.

#### Scenario: Package a concrete implementation
- **WHEN** a value has type `T`, exactly one implementation satisfies interface `I[T]`, and the source explicitly converts the value with `as I`
- **THEN** generated Go calls the dynamic constructor for `I` and the selected implementation rather than emitting a Go type conversion

#### Scenario: Implicitly package at a known target type
- **WHEN** an expression of concrete type `T` is used at a supported site whose expected type is dynamic interface `I`, and exactly one implementation satisfies `I[T]`
- **THEN** the compiler infers packaging without requiring `as I`, and generated Go calls the matching dynamic constructor

#### Scenario: Use dynamic values as function arguments
- **WHEN** a concrete value with a unique implementation is passed to a parameter of dynamic interface type `I`
- **THEN** the argument is packaged for `I` and the generated Go call passes the resulting wrapper

#### Scenario: Reject missing or ambiguous evidence
- **WHEN** a value is explicitly or implicitly packaged and no unique implementation of the requested interface applies to its concrete type
- **THEN** compilation reports the missing or ambiguous implementation at the conversion or expected-type use site

#### Scenario: Reject unavailable constructor metadata
- **WHEN** packaging requires a dynamic constructor that is absent or incompatible in imported package metadata
- **THEN** compilation reports the dependency and the required constructor metadata or ABI version
- **AND** when exactly one implementation was selected, the diagnostic identifies missing or incompatible metadata instead of reporting a missing or ambiguous implementation

#### Scenario: Same-build dependency metadata supports packaging
- **WHEN** a clean build compiles an importer whose dependency declares exactly one matching implementation and provides constructor metadata in the same build
- **THEN** dynamic boxing succeeds for an explicit `as` conversion and for an expected dynamic interface type, including inside a conditional expression

#### Scenario: Do not infer packaging without a target
- **WHEN** concrete expressions have no expected dynamic interface type, such as branches of an unannotated conditional expression
- **THEN** the compiler does not choose a dynamic interface or implementation solely to join those expressions

#### Scenario: Preserve ordinary static typeclass calls
- **WHEN** a typeclass method is called on a value whose concrete type is statically known and no dynamic interface target is expected
- **THEN** existing static typeclass resolution and generated dispatch remain unchanged

### Requirement: Publish package metadata with generated Go sources
A compiled MyGO package SHALL include compiler-readable metadata in its generated Go source artifacts. The metadata SHALL describe the exported MyGO declarations, `impl` declarations, and dynamic implementation adapters needed by a caller, and SHALL be consumable without the dependency's `.mygo` source files. Reconstructed `impl` declarations SHALL retain the implementation form, type parameters, target type, optional interface type, and method signatures needed to resolve typeclass and inherent method calls; method bodies are not required.

#### Scenario: Compile against an implementation package without MyGO sources
- **WHEN** an implementation package has generated Go sources containing compatible MyGO metadata and the caller imports that package
- **THEN** the caller can resolve the exported declarations, implementation methods, and dynamic implementation adapters without reading dependency `.mygo` files

#### Scenario: Add a compiled implementation to a caller
- **WHEN** a caller adds a dependency on a package whose metadata describes a compiled implementation of interface `I`
- **THEN** recompiling the caller makes that implementation available to its dynamic dispatch without recompiling unchanged dependencies

#### Scenario: Reconstruct impl methods from metadata
- **WHEN** a dependency is described only by generated metadata and a caller calls a method declared in one of that package's `impl` blocks
- **THEN** inference resolves the call through the reconstructed implementation declaration and produces the same helper reference as a source-parsed dependency

#### Scenario: Reject missing or incompatible metadata
- **WHEN** dynamic packaging, dispatch, or impl method resolution requires metadata that is missing or has an incompatible schema or adapter ABI
- **THEN** compilation reports the dependency and the required metadata or ABI version
