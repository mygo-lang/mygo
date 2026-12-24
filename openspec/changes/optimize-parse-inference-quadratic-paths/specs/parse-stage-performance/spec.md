# Spec Delta

## ADDED Requirements

### Requirement: Flat element sequences assemble in linear time

The parse stage SHALL assemble a flat sequence of statements, expression runs,
or top-level declarations in time proportional to the number of elements.
Adding one element to the accumulated output SHALL NOT copy the elements
already accumulated, so a long flat sequence does not degrade quadratically.

#### Scenario: A block with thousands of statements stays proportional
- **WHEN** one block contains 2000, 4000, and 8000 sibling statements
- **THEN** the parse time per statement stays roughly constant as the statement
  count grows

#### Scenario: Grouping many top-level declarations stays proportional
- **WHEN** a file contains several thousand top-level declarations grouped into
  declaration nodes
- **THEN** the grouping cost per declaration does not grow with the declaration
  count

#### Scenario: Assembled elements keep their order and bytes
- **WHEN** a flat statement or declaration sequence is assembled
- **THEN** the resulting elements appear in source order and every source byte
  is preserved, matching the pre-optimization tree

### Requirement: A token's text is read from its source span

The lexer SHALL set each token's raw text to the source span the token covers,
and SHALL read that text in one span rather than accumulating it one byte per
step. Lexing a single long token SHALL take time proportional to its length.

#### Scenario: A long string literal lexes proportionally
- **WHEN** a source file contains a string literal or comment spanning many
  kilobytes
- **THEN** lexing that token takes time proportional to its length, and its raw
  text equals the source span it covers

#### Scenario: Ordinary tokens keep their text and kind
- **WHEN** identifiers, numbers, symbols, and quoted tokens are lexed
- **THEN** each token's raw text, kind, and span match the pre-optimization
  lexer output
