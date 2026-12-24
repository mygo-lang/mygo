# Spec Delta

## ADDED Requirements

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
