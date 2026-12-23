# Spec Delta

## MODIFIED Requirements

### Requirement: Verified warm builds avoid repeated front-end work

When the compiler has sufficient verified, version-compatible cached information to establish that a package and its dependencies are unchanged, codegen3 SHALL reuse the package output without repeating full source parsing, Go FFI signature collection, type inference, or code generation for that package. Cached information SHALL be validated against all inputs affecting dependency discovery, diagnostics, generated output, and FFI. Cached information reused for a dependency SHALL describe every declaration an importer can observe, including `impl` method signatures and dynamic boxing metadata, so an importer inferred against the cache resolves the same methods and diagnostics as against parsed source. The compiler SHALL fall back to normal compilation whenever it cannot establish validity, including missing, corrupt, incompatible, or disabled cache data.

#### Scenario: Unchanged warm package
- **WHEN** a previously built package and all relevant inputs are unchanged and its cached records verify successfully
- **THEN** the build reuses the output without full package parsing or Go FFI signature collection and produces the same result as a cold build

#### Scenario: A changed dependency or input
- **WHEN** a source, imported package, relevant Go input, toolchain, build option, or compiler identity changes
- **THEN** affected cached data is invalidated or revalidated before reuse and the result matches a cache-disabled build

#### Scenario: Cached dependency keeps method resolution
- **WHEN** a warm build reuses a verified dependency cache entry and re-infers an importer that calls a typeclass or inherent method declared by that dependency
- **THEN** the importer resolves the same impl methods and produces the same diagnostics and generated Go as a cold build

#### Scenario: Cache record cannot be trusted
- **WHEN** required cached information is missing, malformed, incompatible, or corrupt, or the cache is disabled
- **THEN** the compiler uses the normal compilation path and preserves its diagnostics and output

#### Scenario: Build and test inputs differ
- **WHEN** a build and a test use different source files, external test packages, imports, or build options
- **THEN** a cached result is reused only if it covers the selected inputs and yields the same behavior and diagnostics as an uncached invocation
