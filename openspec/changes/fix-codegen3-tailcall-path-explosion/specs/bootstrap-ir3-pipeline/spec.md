# Spec Delta

## MODIFIED Requirements

### Requirement: Control flow and calls are explicit in the IR

The IR SHALL classify calls as direct, closure, method, dictionary, or foreign; SHALL mark calls in tail position; and SHALL represent join points and pattern-match failure with explicit continuation constructs rather than implicit flags. Tail-call marking SHALL preserve tail positions that are lowered into a match result continuation or a jump that delivers the function result.

#### Scenario: Tail call in a switch arm is marked tail
- **WHEN** a function's final expression is a switch whose selected arm calls the same or a mutually recursive function
- **THEN** that call is represented as a tail call in the IR

#### Scenario: Tail call survives match lowering
- **WHEN** a function's final expression is a switch and the arm that supplies the result contains a recursive tail call
- **THEN** the lowered IR still marks that call as a tail call even when the arm delivers its value through a jump to a result continuation

#### Scenario: Guard failure targets the next arm
- **WHEN** a switch arm has a guard that evaluates to false
- **THEN** the IR expresses the transfer as an explicit failure continuation rather than a mutable matched flag
