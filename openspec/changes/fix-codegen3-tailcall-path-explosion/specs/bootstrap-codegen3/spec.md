# Spec Delta

## MODIFIED Requirements

### Requirement: Tail-call lowering preserves symbols and bounds stack growth

codegen3 SHALL lower tail-call cycles among statically known targets into loops or state machines that do not grow the Go stack per iteration, including tail positions inside lowered pattern matches and one-member self-recursive SCCs. Source-level exported function symbols SHALL remain available with their original names and signatures. Tail calls through unknown closures or dynamic dispatch MAY remain ordinary calls.

#### Scenario: Mutual recursion is stack-safe
- **WHEN** two mutually recursive functions in one tail-call cycle run for a large number of iterations
- **THEN** execution does not overflow the Go stack

#### Scenario: Exported symbol remains
- **WHEN** an optimized function is exported from its MyGO package
- **THEN** generated Go still exposes a function with the source-level name and signature

#### Scenario: Match-contained tail recursion is stack-safe
- **WHEN** a statically known function calls itself in tail position from a pattern-match arm and iterates over a large collection
- **THEN** generated Go uses a loop or state machine and does not grow the Go stack per iteration

#### Scenario: Single-member self-tail SCC is lowered
- **WHEN** a function forms a one-member strongly connected component through a tail call
- **THEN** codegen3 lowers that cycle without relying on Go recursion
