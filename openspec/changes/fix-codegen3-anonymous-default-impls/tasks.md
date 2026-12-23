# Tasks

## 1. Shared impl normalization and IR3

- [ ] 1.1 Add the shared anonymous-default implementation normalization helper in `internal/mygo/common2`, covering the target and interface rewrite and the generic-interface lookup contract. Verify with `internal/mygo/common2/common2_test.mygo` cases for an anonymous `impl Backend[Concrete]`, a named implementation left unchanged, and an inherent generic implementation left unchanged, then run `go run ./cmd/mygo sync internal/mygo` and `go test ./internal/mygo/common2`.
- [ ] 1.2 Apply the normalization pass in `internal/mygo/ir3` after `ResolveDictionaryCalls` inside `BuildPackageWithInterfacesAndRequirements`, using local and external interface declarations. Verify with an IR3 test that an anonymous implementation produces `Interface = Some(interface application)`, `Target = first argument`, and the matching receiver name, then run `go run ./cmd/mygo sync internal/mygo` and `go test ./internal/mygo/ir3`.
- [ ] 1.3 Apply the shared predicate in `codegen2.BuildInstanceMethodTableAt` before deriving impl stems and receivers, using declarations from the package and imported packages. Verify with a codegen2 test that an anonymous implementation entry carries the concrete receiver and `MygoIT...` symbol, then run `go run ./cmd/mygo sync internal/mygo` and `go test ./internal/mygo/codegen2`.

## 2. codegen3 emission and regression coverage

- [ ] 2.1 Add codegen3 emission tests for normalized typeclass implementations with multiple concrete targets, covering distinct `MygoIT...` helper symbols and matching dynamic adapter symbols. Verify with `go run ./cmd/mygo sync internal/mygo` and `go test ./internal/mygo/codegen3`.
- [ ] 2.2 Add an end-to-end compiler test in `internal/mygo/compiler` with one package declaring three anonymous default implementations of the same interface and a consumer that boxes each concrete type as the interface and calls the method. Build and run the fixture through codegen3 and codegen2, then compare generated dispatch references and runtime results. Verify the test invokes the real Go build or test command and passes under `go test ./internal/mygo/compiler`.
- [ ] 2.3 Extend the cross-package codegen3 dynamic boxing cache test to use multiple anonymous default implementations and perform a real Go build on generated output, including a warm-cache rebuild. Verify the consumer references producer-emitted adapter symbols, the build succeeds, and `go test ./internal/mygo/compiler` passes.

## 3. Integration check

- [ ] 3.1 Run the repository self-host sync and full Go test suite with `go run ./cmd/mygo sync internal/mygo` and `go test ./...`, and verify all existing tests plus the new parity and cache tests pass.
