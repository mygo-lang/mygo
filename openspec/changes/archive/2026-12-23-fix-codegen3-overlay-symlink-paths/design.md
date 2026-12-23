# Design

## Context

See proposal.md for the failure. Two path spellings exist for the same directory when the working directory includes a symlink: the logical spelling the shell and Go toolchain use (for example `/data/...`) and the physical spelling after resolving symlinks (for example `/zfs-single/...`). `go build -overlay` matches overlay keys against the logical path. codegen3 currently writes manifest records with the physical spelling because `codegen3ManifestDirectory` resolves symlinks before recording the package directory. The overlay builder then computes `filepath.Rel` between the logical module root and the physical record directory, gets a `../` result, treats the package as external, and omits it from the overlay.

## Goals / Non-Goals

**Goals:**

- Overlay entries for in-module packages are keyed under the same path spelling the Go toolchain was invoked with.
- Containment checks continue to reject packages that only appear to be inside the module because of a symlink.

**Non-Goals:**

- Changing how the Go toolchain is invoked or which working directory it receives.
- Changing cache keys, manifest format, or the physical-path layout under the codegen3 output root.

## Decisions

### Canonicalize both sides only for the containment check

`codegen3OverlayFromManifest` keeps receiving the module root as the caller spelled it. For each manifest record it resolves symlinks on both the module root and the record directory, computes the package-relative path from the resolved pair, and then builds the overlay key under the unresolved module root. Packages whose resolved directory is outside the resolved module root stay skipped, preserving the existing rejection of symlink escapes. This avoids changing `codegen3ManifestDirectory`, whose canonical output is also used by output-path containment and by cache summaries that should not depend on how a path was spelled.

Alternative considered: record the logical path in the manifest instead of resolving symlinks there. That makes the manifest depend on the spelling of the current working directory and requires revisiting every containment check that compares manifest directories to module roots. Translating at the overlay boundary keeps canonical containment intact and touches one function.

### Cover the failure with a build-level regression test

The test creates a module under a temporary directory, adds a symbolic link to that directory, runs a codegen3 build from the link path, and checks both that the package builds and that the overlay generated for it is non-empty. A second case points an in-module package directory at a directory outside the module and asserts the package is still excluded from the overlay. This matches the reported failure more closely than unit-testing the helper in isolation.

### Pin the child process PWD to the build directory

The Go toolchain resolves its working directory from the inherited `PWD` when that variable points at the process directory, and it uses that spelling for overlay matching. A parent process whose `PWD` does not match the directory passed to the build (a Go test binary, for example) would make the toolchain fall back to the physical path and miss every overlay entry again. `codegen3RunGo` therefore replaces `PWD` with the absolute directory it sets on the child command. The alternative, translating overlay keys back to the physical path, conflicts with the toolchain's own path spelling and cannot satisfy both callers.

## Risks / Trade-offs

- A module path with a symlink in only some of its parent segments still resolves consistently because both sides use `filepath.EvalSymlinks` before `filepath.Rel`. If either path cannot be resolved, the existing behavior applies and the entry is skipped.
- Overlay keys now follow the module root spelling passed to the build. If a caller changes working directories between generating the manifest and running `go build`, the key would no longer match. The build driver runs both in the same process and directory, so this does not occur in the supported flow.
