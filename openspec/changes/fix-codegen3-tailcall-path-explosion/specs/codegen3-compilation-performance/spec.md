# Spec Delta

## ADDED Requirements

### Requirement: Transitive dependency output collection is bounded

When codegen3 reuses verified typed dependency summaries, the compiler SHALL collect generated output paths for each reachable dependency without duplicating entries or re-expanding subgraphs that were already visited in the same build. Collected output membership SHALL match a cache-disabled build.

#### Scenario: Shared dependency appears through multiple importers
- **WHEN** a cold or warm codegen3 build compiles a package graph where several importers share a common dependency subtree
- **THEN** each generated output path is collected once and the output list size stays bounded by the reachable packages and their files

#### Scenario: Self-host cold build succeeds
- **WHEN** a codegen3 self-hosted compiler builds the compiler packages with an empty codegen3 cache
- **THEN** dependency output collection and stack usage stay bounded, and the build succeeds without stack overflow

#### Scenario: Cached and uncached output sets match
- **WHEN** the same package is built with the codegen3 cache enabled and disabled
- **THEN** the generated outputs supplied to the Go toolchain have the same membership
