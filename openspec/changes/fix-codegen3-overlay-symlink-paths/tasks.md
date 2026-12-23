# Tasks

## 1. Overlay path mapping

- [ ] 1.1 Update `codegen3OverlayFromManifest` in `internal/mygo/compiler/codegen3_cache.mygo` so it resolves symlinks on the module root and each manifest record directory before computing the package-relative path, then builds the overlay key under the module root as passed to the build. Verify with `go test ./internal/mygo/compiler -run TestCodegen3` that existing overlay and containment tests still pass.
- [ ] 1.2 Add a regression test in `internal/mygo/compiler` that creates a module, reaches it through a symbolic link, runs a codegen3 build for a MyGO-only package, and asserts the generated overlay has entries for the package. Verify with `go test ./internal/mygo/compiler -run TestCodegen3OverlaySymlink`.
- [ ] 1.3 Add a containment test where an in-module package directory is a symbolic link to a directory outside the module and verify the package produces no overlay entry beneath the module root.

## 2. End-to-end verification

- [ ] 2.1 Run the reported command from a symlinked path against a MyGO-only package and verify the build no longer fails with `no Go files`; record the result in the change.
