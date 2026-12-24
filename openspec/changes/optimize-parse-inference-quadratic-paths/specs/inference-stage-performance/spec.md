# Spec Delta

## ADDED Requirements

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
