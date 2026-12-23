# Spec Delta

## ADDED Requirements

### Requirement: Anonymous default impls provide typeclass evidence per concrete argument

An `impl Interface[Concrete]` declaration SHALL act as the typeclass implementation of `Interface` for `Concrete`. Each concrete argument SHALL have its own implementation identity and evidence so values of different concrete types can be packaged as one interface without sharing a helper symbol. Both bootstrap backends SHALL apply the same identity, constructor selection and dispatch behavior to this form.

#### Scenario: Distinct evidence for distinct concrete arguments

- **WHEN** one package declares anonymous default implementations of `Interface` for concrete types `A` and `B`
- **THEN** the compiler assigns separate implementation identities and dynamic constructor metadata to `A` and `B`, and each boxes with its own evidence

#### Scenario: Backend parity for anonymous default impls

- **WHEN** the same program uses anonymous default implementations to box concrete values as a shared interface and invokes the interface methods on codegen2 and codegen3
- **THEN** both generated programs build and produce the same runtime results

#### Scenario: Metadata consumers use the anonymous implementation identity

- **WHEN** a consumer packages a value through a dependency whose anonymous default implementation is described by compiled metadata
- **THEN** the constructor wrapper and dispatch call use the same implementation identity and adapter as a source-parsed build
