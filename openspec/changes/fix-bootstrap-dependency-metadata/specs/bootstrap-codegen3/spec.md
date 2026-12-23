# Spec Delta

## MODIFIED Requirements

### Requirement: No metadata artifact is emitted

codegen3 SHALL NOT write a package metadata file or other generated artifact beside MyGO sources in the source tree. Compiler metadata retained in the build output or cache entry for a compiled package SHALL remain available to packages that import it in the same build and to verified warm cache hits, and SHALL include the declarations, impl methods, and dynamic implementation evidence importers need. Dependency information SHALL come from the package compiled in the same build or its verified cache entry, and SHALL NOT be obtained by probing for a metadata file beside the dependency sources.

#### Scenario: No metadata file is produced
- **WHEN** a package is compiled by codegen3
- **THEN** no `zz_mygo_metadata.gen.go` or equivalent metadata artifact is written beside the package's `.mygo` sources

#### Scenario: Dependencies are source-derived
- **WHEN** a package imports another MyGO package
- **THEN** the importing build obtains that package's declarations from the package compiled in the same build or from its verified cache entry, without reading a metadata file beside the dependency sources

#### Scenario: Cold build resolves cross-package dynamic boxing
- **WHEN** codegen3 compiles a clean multi-package project whose importer dynamically boxes a dependency type that has exactly one matching implementation
- **THEN** the importer's inference obtains the dependency's constructor metadata from the build output and packaging succeeds

#### Scenario: Verified cache hit keeps dependency evidence
- **WHEN** a warm codegen3 build reuses a verified dependency cache entry while an importer is inferred
- **THEN** the importer sees the same exported declarations, impl methods, and dynamic boxing metadata as in a cold build

### Requirement: FFI and dynamic dispatch remain functional

codegen3 SHALL generate the adapters required by Go FFI calls and dynamic-typeclass dispatch for canonical representations. Go `error` results SHALL map to `Result` variants, and dynamic wrappers SHALL continue to dispatch to the selected implementation.

#### Scenario: Go error becomes Err
- **WHEN** a generated FFI call receives a non-nil Go error
- **THEN** the MyGO-visible result is `Err` carrying that error

#### Scenario: Dynamic implementation is selected
- **WHEN** a dynamic typeclass value wraps a concrete implementation and a method is invoked
- **THEN** the generated dispatch calls the wrapped implementation

#### Scenario: Cross-package dynamic boxing and dispatch match a cold build
- **WHEN** a dependency is compiled in the same build or restored from a verified cache entry and its concrete value is boxed into an interface wrapper in the importer
- **THEN** boxing and dispatch select the same implementation and produce the same result as when the dependency was parsed from source
