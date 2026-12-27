# Proposal

## Why

After merge `b1f2c8d`, a compiler binary self-hosted with `--codegen3 --opt-level 2` fails on a cold codegen3 cache while building `./cmd/mygo-lsp`. The binary overflows the Go stack inside `appendBootstrapStringsAt` after processing about 5.6 million path entries. Warm cache builds hide the failure.

Two defects combine here. The IR match lowering in `ir3/match.mygo` turns switch arms into `JumpExpr` nodes targeting a result block, so `optimizer3.Tailcall3` no longer recognizes the recursive call as being in tail position. A self-hosted `mygo3` therefore compiles `appendBootstrapStringsAt` and similar match-recursive functions as ordinary Go recursion. The merged `bootstrapWalkImports` path from commit `441eeb6` also appends transitive files for every verified dependency summary hit without deduplication, producing the multi-million-entry list that triggers the stack growth.

## What Changes

- Recognize tail positions that pass through lowered pattern matches, including `JumpExpr` arguments that deliver the result of a function-level match, and preserve that information through the optimizer.
- Lower eligible match-contained tail calls in codegen3, including one-member self-recursive SCCs, so iteration over large collections does not consume Go stack frames.
- Deduplicate generated output paths collected during transitive dependency walks and avoid repeating work for dependencies already visited in the same build.
- Add regression coverage for switch-arm tail recursion, cold-cache self-host builds, and transitive dependency output collection.
- Keep source-level function symbols and signatures, diagnostics, cache keys, and repository-clean output unchanged.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `bootstrap-ir3-pipeline`: Tail-call marking SHALL treat calls delivered through match result continuations as tail calls.
- `bootstrap-codegen3`: Tail-call lowering SHALL handle match-contained recursion and single-member self-recursive SCCs without stack growth, and dependency output collection SHALL remain bounded on shared dependency graphs.
- `codegen3-compilation-performance`: Verified dependency summary reuse SHALL NOT amplify the collected output path list or repeat transitive dependency traversal for already visited packages.

## Impact

Affected code includes `internal/mygo/optimizer3/tailcall*.mygo`, `internal/mygo/compiler/bootstrap.mygo`, and generated Go files for the touched compiler packages. Tests will cover IR match lowering, optimizer rewriting, codegen3 emission, and bootstrap cache behavior. No MyGO language syntax, metadata schema, or exported ABI changes are planned.
