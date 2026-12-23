# Spec Delta

## MODIFIED Requirements

### Requirement: Cross-package interface method calls type-check
When a MyGO package imports another MyGO package and calls an interface or
typeclass method on a value of an imported package type (for example
`concurrency.MakeChan[Int](4)` followed by `ch.Send(7)` / `ch.Receive()`, where
`Send` / `Receive` are declared via `impl ... : Interface` blocks in the
imported package), bootstrap inference SHALL resolve the method through the
imported package's impl/typeclass symbols instead of failing with an
`unknown field` diagnostic. The same resolution SHALL apply when the imported
package is described by compatible compiled metadata rather than parsed
source, including a verified codegen3 cache hit.

#### Scenario: A consumer calls an imported channel's interface methods
- **WHEN** a package in module A imports module B's `lib/concurrency` and
  calls `Send`, `Receive`, `Len`, and `Cap` on a value produced by
  `MakeChan[Int]`
- **THEN** bootstrap inference SHALL accept the program and infer each method
  call to the type declared by the imported package's impl

#### Scenario: A sibling package in the same module calls an imported method
- **WHEN** two packages live in the same Go module and one imports the other
  (e.g. `import jsonlib "example.com/mod/jsonlib"` then `doc.Parse(s)`)
- **THEN** bootstrap inference SHALL resolve `Parse` through `jsonlib`'s impl
  symbols without an `unknown field` diagnostic

#### Scenario: A metadata-described dependency keeps typeclass methods
- **WHEN** an importer is inferred against an imported package whose declarations came from compatible metadata or a verified codegen3 cache entry and the importer calls a typeclass method declared by that package
- **THEN** inference resolves the method through the reconstructed impl declaration and does not report `unknown field`

### Requirement: Cross-package inherent impl method calls type-check
When a MyGO package calls an inherent impl method on a value of an imported
package type (a method declared in an `impl` block with no interface, bound
directly to the nominal type), bootstrap inference SHALL resolve the method
through the imported package's inherent impl symbols. The same resolution
SHALL apply when the imported package is described by compatible metadata.

#### Scenario: A consumer calls an imported struct's inherent method
- **WHEN** a package imports another package and calls a method that the
  imported package declares in an inherent `impl` block on its exported
  struct type
- **THEN** bootstrap inference SHALL accept the program and infer the call
  using the imported package's inherent impl symbol

#### Scenario: A metadata-described dependency keeps inherent methods
- **WHEN** an importer is inferred against an imported package described by compatible metadata and the importer calls an inherent impl method declared by that package
- **THEN** inference accepts the call and resolves the imported package's inherent impl helper
