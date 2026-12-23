# Spec Delta

## ADDED Requirements

### Requirement: Anonymous default impls emit distinct helpers and adapters

codegen3 SHALL treat an `impl Interface[Concrete]` declaration as the typeclass implementation of `Interface` for `Concrete` when `Interface` is a declared generic interface. Each such implementation SHALL emit helper symbols and dynamic adapter symbols that include the concrete target and interface arguments, matching codegen2. Generated Go for a package with multiple anonymous default implementations of one interface SHALL build, and dynamic dispatch SHALL reach the selected implementation.

#### Scenario: Multiple anonymous default impls in one package

- **WHEN** codegen3 compiles a package declaring `impl Backend[A]`, `impl Backend[B]` and `impl Backend[C]` for the same generic interface
- **THEN** each implementation emits a distinct helper derived from its concrete target and interface arguments, and no Go package-level name is declared twice

#### Scenario: Producer emits matching dynamic adapters

- **WHEN** an anonymous default implementation of an interface with a dynamically supported method is compiled by codegen3
- **THEN** the producer output defines the dynamic adapter symbol recorded in package metadata and referenced by generated dispatch code

#### Scenario: Dynamic dispatch reaches the selected implementation

- **WHEN** a caller boxes concrete values as a shared interface and invokes the interface method through the dynamic API
- **THEN** the generated Go builds and calls the method from the anonymous default implementation for each concrete type

#### Scenario: Receiver-style calls use the emitted helper symbol

- **WHEN** codegen3 lowers a call that resolves to an anonymous default implementation
- **THEN** the call references the same helper symbol that codegen3 emits for that concrete target
