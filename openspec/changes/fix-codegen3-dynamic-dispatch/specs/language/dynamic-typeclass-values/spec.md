# Spec Delta

## ADDED Requirements

### Requirement: Dynamic typeclass values behave identically across bootstrap backends

The default bootstrap backend and codegen3 SHALL provide the same dynamic typeclass behavior for the same accepted source: packaging across package boundaries, generated wrapper and dispatch API availability, selected implementation evidence, generic method dispatch allowed by the adapter ABI, and diagnostics for ambiguous, missing, or unsupported cases.

#### Scenario: Cross-package boxing and dispatch parity
- **WHEN** the same multi-package program dynamically boxes values implementing a shared interface and calls the interface methods on both bootstrap backends
- **THEN** both generated programs compile, produce the same runtime results, and report no differing diagnostics

#### Scenario: Cross-backend diagnostics parity
- **WHEN** dynamic packaging fails because no unique implementation exists or the selected implementation lacks supported adapter methods
- **THEN** both backends reject the program with equivalent diagnostics

#### Scenario: Codegen3 matches a cold build on a warm cache
- **WHEN** a program using cross-package dynamic typeclass values is built by codegen3 on a warm cache
- **THEN** its generated API and runtime behavior match a cold codegen3 build and codegen2
