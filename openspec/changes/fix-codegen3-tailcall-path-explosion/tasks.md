# Tasks

## 1. Tail-call marking and lowering through lowered matches

- [ ] 1.1 Add optimizer3 regression tests for tail calls delivered through a lowered match result jump, covering self recursion, mutual recursion, a non-recursive tail call, an explicit `return` of a match, and a nested closure boundary. Refresh generated test files and run `GOCACHE=/tmp/mygo-gocache go test ./internal/mygo/optimizer3` to confirm the new match-continuation cases fail before the implementation change.
- [ ] 1.2 Update `internal/mygo/optimizer3/tailcall.mygo` to collect function-result block labels and mark calls that are the single argument of a `JumpExpr` to those labels. Verify the new tests pass and existing `Tailcall3` tests still pass.
- [ ] 1.3 Update `internal/mygo/optimizer3/tailcall_rewrite.mygo` and lowering so eligible self-tail and dispatcher calls inside result jumps bypass the jump, while a non-recursive tail call keeps its result jump. Verify optimizer3 tests for self SCCs, mutual SCCs, idempotence, and non-recursive match-arm value returns pass.
- [ ] 1.4 Add codegen3 tests that generate Go for switch-arm self and mutual tail calls and assert loop or state-machine emission plus stack-safe execution over a large iteration count. Refresh generated test files and run `GOCACHE=/tmp/mygo-gocache go test ./internal/mygo/codegen3` to verify the generated code uses a loop and does not recurse per iteration.
- [ ] 1.5 Refresh checked-in generated Go for the changed optimizer3 MyGO sources with `go run ./cmd/mygo sync internal/mygo/optimizer3`, and document match-lowered tail continuations in `docs/compiler/mutual-tailcall.md`. Verify `go test ./internal/mygo/optimizer3 ./internal/mygo/codegen3` passes and the doc describes the supported case.

## 2. Bounded transitive dependency output collection

- [ ] 2.1 Add a compiler regression test with a diamond dependency graph, verified typed summaries, and a package that reaches a shared dependency through multiple importers. Assert every generated output path appears once, the collected list stays bounded by reachable files, and cache-enabled and cache-disabled membership match. Refresh generated test files and run `GOCACHE=/tmp/mygo-gocache go test ./internal/mygo/compiler` to confirm the duplicate-path case fails before the fix.
- [ ] 2.2 Add a per-build dependency output memo to `BootstrapState` and all state constructors, plus an order-preserving set-backed unique append helper. Update `bootstrapWalkImports` in `internal/mygo/compiler/bootstrap.mygo` to reuse the memo instead of re-expanding a visited dependency subtree. Verify the new compiler test passes and first-seen output order is stable.
- [ ] 2.3 Refresh checked-in generated Go files for the compiler package with `go run ./cmd/mygo sync internal/mygo/compiler`, then run `GOCACHE=/tmp/mygo-gocache go test ./internal/mygo/compiler` including the warm-cache and cold-cache coverage. Verify no duplicated paths and no test regressions.
- [ ] 2.4 Add or extend a compiler cache test that changes a shared dependency between two builds and verifies the memo does not serve stale outputs. Verify the changed-dependency test produces the same output set as a cache-disabled build.

## 3. Self-host and integration verification

- [ ] 3.1 Build the bootstrap compiler with `go build -o /tmp/mygo-codegen2 ./cmd/mygo`, build a codegen3 self-hosted compiler with `MYGO_CACHE=/tmp/mygo-sh-build /tmp/mygo-codegen2 --codegen3 --opt-level=2 build -o /tmp/mygo-codegen3 ./cmd/mygo`, then run the reported command with an empty cache: `MYGO_CACHE=$(mktemp -d) /tmp/mygo-codegen3 --codegen3 --opt-level=2 build -o /tmp/mygo-lsp ./cmd/mygo-lsp`. Verify exit code 0, no stack overflow, and the output binary exists.
- [ ] 3.2 Run the relevant suites with `GOCACHE=/tmp/mygo-gocache go test ./internal/mygo/optimizer3 ./internal/mygo/codegen3 ./internal/mygo/compiler` and `git diff --check`. Verify all checks pass.
- [ ] 3.3 Update `HISTORY.md` with the match-lowered tail-call fix and dependency output deduplication, including the cold-cache self-host verification result. Verify the entry records the affected merge history and commands run.
