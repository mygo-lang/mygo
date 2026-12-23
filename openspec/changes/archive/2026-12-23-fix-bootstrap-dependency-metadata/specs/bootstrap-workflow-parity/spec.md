# Spec Delta

## ADDED Requirements

### Requirement: Sync and build generate workspace dependencies before importers

Bootstrap `sync` and `build` SHALL compile an imported MyGO package whose sources are available in the workspace before inferring the package that imports it, so the dependency's generated Go and implementation metadata exist regardless of directory name order or which package directory the command selects. A dependency supplied as compiled metadata without MyGO sources SHALL remain metadata-only. The written-file result SHALL be deterministic and contain each path once.

#### Scenario: Clean sync with importer-first directory order
- **WHEN** a clean module places an importing `cmd` package lexically before the package whose `impl` it uses and `mygo sync .` runs
- **THEN** the provider package's generated Go and metadata are produced before the importer is inferred and the sync succeeds

#### Scenario: Building one package directory generates workspace dependencies
- **WHEN** `mygo build ./cmd/app` runs on a clean checkout whose `cmd/app` imports another MyGO package in the same module
- **THEN** the imported workspace package is generated before inference and the Go build has its generated sources

#### Scenario: Reported files stay deterministic and unique
- **WHEN** a dependency is generated during an importer's import walk and its directory is also a sync target
- **THEN** each generated path appears once in the sorted written-file result

#### Scenario: Metadata-only dependency is not regenerated
- **WHEN** an import resolves to a package that ships generated Go and metadata without MyGO source
- **THEN** bootstrap consumes that metadata and does not write into the source location
