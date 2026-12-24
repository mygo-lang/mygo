# inference-stage-performance Specification

## Purpose

Defines how self-hosted type inference scales with package declarations, local
bindings, and import surfaces while preserving diagnostics, inferred types,
typed ASTs, environment ordering, and generated output.

## Requirements

### Requirement: Inference cost scales with declarations, bindings, and imports

Type inference SHALL take time roughly proportional to the number of
declarations, local bindings, and imported symbols in a package. Per-unit cost
SHALL NOT grow as those counts grow, and repeating the same import surface
across source files SHALL NOT repeat its full conversion for every inference
phase.

#### Scenario: Declaration-heavy packages stay proportional
- **WHEN** the same declaration shape is inferred at increasing package sizes
- **THEN** the time per declaration stays roughly constant instead of growing
  with the declaration count

#### Scenario: Local-binding-heavy functions stay proportional
- **WHEN** a function body contains increasing numbers of sequential `let` and
  `var` bindings
- **THEN** the time per binding stays roughly constant and inference does not
  degrade quadratically

#### Scenario: Reused imports do not multiply work
- **WHEN** many source files import the same Go and MyGO packages
- **THEN** the inference stage does not repeat the full import conversion once
  per predeclaration pass, symbol-table pass, inference pass, and output pass

### Requirement: Imported environments are reused without changing lookup semantics

The inference setup SHALL build each source file's imported environment once
and reuse it across declaration predeclaration, symbol-table construction,
source inference, and package-output construction. Cached import batches SHALL
include their lookup index and free-variable union, and a cache hit SHALL NOT
rebuild those structures.

#### Scenario: Shadowing and environment order are preserved
- **WHEN** a local declaration, a MyGO import, and a Go import expose the same
  member name
- **THEN** lookup resolves the same binding, in the same precedence order, as
  before the optimization

#### Scenario: Exported environments keep their order
- **WHEN** a package's inferred environment is converted to its ordered entry
  list for downstream consumers
- **THEN** the entry order and duplicate-name precedence are unchanged

#### Scenario: Changed imports invalidate reusable batches
- **WHEN** a Go package signature or a MyGO package declaration surface changes
- **THEN** inference rebuilds the affected cached batch instead of reusing a
  stale lookup index or free-variable union

### Requirement: Observable inference results are unchanged

The type-inference stage SHALL preserve every existing diagnostic, inferred
type, predicate, substitution result, typed AST shape, declaration order, and
environment entry value. Accepted sources SHALL generate byte-identical Go
output after the optimization.

#### Scenario: Differential corpus stays equal
- **WHEN** the repository corpus is inferred through the changed compiler
- **THEN** every file that previously succeeded still succeeds, and every
  diagnostic keeps its text, span, and ordering

#### Scenario: Generated Go stays byte-identical
- **WHEN** the repository is regenerated after the optimization
- **THEN** every pre-existing generated Go file stays byte-identical, with the
  benchmark's own generated test file as the only permitted addition

#### Scenario: Regeneration reaches a fixed point
- **WHEN** the changed compiler is rebuilt and used to sync the repository a
  second time
- **THEN** the second generation matches the first byte for byte

### Requirement: Inference-stage performance is measured

The repository SHALL provide benchmarks for declaration-heavy packages,
local-binding-heavy functions, Go FFI import surfaces, MyGO import surfaces,
and a pinned real package. Each benchmark SHALL report nanoseconds per
operation, bytes per operation, and allocations per operation, and SHALL make
cold and warm import-cache behavior observable.

#### Scenario: Benchmarks report time and allocations
- **WHEN** the inference benchmarks run with allocation reporting enabled
- **THEN** each workload reports nanoseconds per operation, bytes per operation,
  and allocations per operation

#### Scenario: Import-cache behavior is visible
- **WHEN** a benchmark runs with an empty import cache and again with a warm
  import cache
- **THEN** both results are reported separately so cache reuse cannot hide cold
  inference cost

### Requirement: Typed declaration positions assemble in linear time

The inference stage SHALL build the typed declaration position list in one pass
over the declarations, without copying the positions already accumulated for
each declaration. The position list SHALL keep the same order and values, and
the cost SHALL stay proportional to the declaration count.

#### Scenario: A declaration-heavy package stays proportional
- **WHEN** a package with 2000, 4000, and 8000 declarations builds its typed
  declaration positions
- **THEN** the cost per declaration stays roughly constant and allocated bytes
  do not grow quadratically

#### Scenario: Positions keep their order and import filtering
- **WHEN** a source file mixes import declarations with value and type
  declarations
- **THEN** the produced positions match the pre-optimization list in order and
  value, with import declarations excluded as before

### Requirement: Predeclaration name lookup is constant per name

Resolving a name against the environment built during predeclaration SHALL NOT
walk a scope chain whose length grows with the number of declarations already
predeclared. Signature resolution and declared-entry extraction SHALL stay
proportional to the declaration count, and lookup SHALL keep the existing
newest-first precedence and shadowing.

#### Scenario: A single-file package with many declarations stays proportional
- **WHEN** one source file declares several thousand functions and types and
  their signatures reference earlier declarations
- **THEN** predeclaration time per declaration stays roughly constant as the
  declaration count grows

#### Scenario: Shadowing and environment order are preserved
- **WHEN** a later declaration shadows an earlier name, or a type and a value
  share a name
- **THEN** lookup resolves the same binding and the exported environment keeps
  the same entry order as before the optimization

### Requirement: Declaration-name deduplication does not rescan accumulated names

Collecting the distinct names declared by a source file SHALL test membership
without rescanning the names already collected for each new name. The collected
names SHALL keep first-occurrence order, and empty names SHALL be skipped as
before.

#### Scenario: Many distinct names stay proportional
- **WHEN** a source file declares several thousand distinct names
- **THEN** name collection takes time proportional to the declaration count
  rather than its square

#### Scenario: Duplicate and empty names behave as before
- **WHEN** a source file repeats a name or contains an empty name
- **THEN** the collected list keeps the first occurrence of each name, in
  first-occurrence order, and omits empty names

### Requirement: Name lookup during expression inference stays proportional to binding count

Resolving a name against the environment of an expression under inference SHALL
consult a per-layer cache of ancestor resolutions after the layer's own binding
misses, so repeated lookups of a name bound in an enclosing scope do not walk a chain
whose length grows with the number of bindings already introduced in the same
function body. Lookup SHALL preserve the existing newest-first precedence, shadowing,
and the distinct handling of type-level versus value-level bindings.

#### Scenario: A long binding chain with a base-scope reference stays proportional
- **WHEN** a function body declares an increasing number of sequential bindings that
  each reference a name bound in the function parameter scope
- **THEN** the inference time per binding stays roughly constant instead of growing
  with the number of earlier bindings

#### Scenario: Shadowing and precedence are preserved
- **WHEN** an inner binding shadows an outer name of the same kind, or a type and a
  value share a name
- **THEN** lookup resolves the same binding, with the same precedence, as before the
  optimization

#### Scenario: Imported and local scopes resolve identically
- **WHEN** a name resolves only through an imported package batch, an enclosing local
  scope, or the parameter scope
- **THEN** each path returns the same scheme it returned before the optimization

### Requirement: Folding statement substitutions scales with statement count

Combining a statement's substitution into the substitution accumulated for the
preceding statements of the same block SHALL touch only the new statement's bindings
and SHALL NOT re-materialize the entire accumulated binding list on every statement.
The combined substitution SHALL resolve every variable to the same type, in the same
lookup priority, and with the same generalization result as before.

#### Scenario: A long block stays proportional
- **WHEN** a block contains an increasing number of statements that each bind at least
  one fresh variable
- **THEN** the time to fold each statement's substitution stays roughly constant
  instead of growing with the number of preceding statements

#### Scenario: Composition order and shadowing are preserved
- **WHEN** two substitutions bind the same variable identifier
- **THEN** the folded substitution keeps the existing lookup priority for that
  identifier

#### Scenario: Empty side short-circuits
- **WHEN** either substitution being folded is empty
- **THEN** the fold returns the other substitution without copying its bindings
