# Design

## Context

See [proposal.md](proposal.md) for the failure and its merge history. The relevant pipeline stages are:

- `ir3/match.mygo` lowers each `switch` into a decision chain plus a result block. Each successful arm becomes `JumpExpr(doneLabel, [arm.Body])`, and the done block returns its result parameter.
- `optimizer3.Tailcall3` marks calls in tail position, builds the tail-call graph, and lowers multi-member SCCs into dispatcher functions. Single-member self-recursive SCCs rely on codegen3's direct self-tail loop lowering.
- `codegen3` lowers a tail `ApplyExpr` to loop assignments and `continue` when `scanBodyPresence` reports a self-tail call and `selfTailOrReturn` sees the function as its own callee.
- `compiler/bootstrap.mygo` collects transitive generated files during `bootstrapWalkImports` when verified typed dependency summaries are available.

After match lowering, `markTail` stops at `JumpExpr` because the recursive call sits inside an argument that delivers a result through a join. Even when a call is marked, codegen3 emits `JumpExpr` arguments as ordinary expressions assigned to join parameters, so it has no way to turn that call into a loop iteration. On the bootstrap side, `bootstrapWalkImports` recursively walks a dependency's imports for every verified summary hit and appends files without deduplication or a visited set.

## Goals / Non-Goals

Goals:

- Mark tail calls that deliver a function result through lowered match result continuations, and preserve that marking through optimizer3 lowering.
- Emit stack-safe loops or state machines for direct self-tail recursion and for dispatcher calls reached through those continuations.
- Collect unique dependency output paths with bounded traversal for shared dependency graphs.
- Keep source-level symbols, signatures, diagnostics, cache keys, and repository-clean output unchanged.

Non-Goals:

- Replacing the IR match-lowering strategy or removing result joins from IR.
- Changing Go stack limits or relying on stack snapshots in tests.
- Extending tail-call optimization to unknown closures, interface dispatch, or heterogeneous SCCs.
- Changing metadata schema, cache format, or adapter ABI.

## Decisions

### Treat function-result jumps as tail continuations during marking

Before marking a function body, collect the labels of blocks that serve as the function's result continuation. A block qualifies when it sits in a tail position of the function body and its body is a bare reference to one of its parameters. Match lowering creates exactly this shape for its done block. Ordinary join blocks have different bodies and are not collected.

`markTail` then traverses the full tail-context expression tree and marks an `ApplyExpr` when it is in a normal tail position or when it is the single argument of a `JumpExpr` whose label is a collected result continuation. The traversal must reach the decision chain that precedes the result block in the `SeqExpr` produced by match lowering. It still must not descend into nested function or `LetRec` binding bodies.

Alternatives considered:

- Mark every `JumpExpr` argument as tail. Ordinary joins can consume an argument value without returning it from the function, so this would introduce invalid loop transformations.
- Teach codegen3 to treat all `JumpExpr` arguments as tail positions. The optimizer owns tail-position analysis, and duplicating it in the backend would let the two disagree.

### Lift eligible result jumps during optimizer3 lowering

A tail call that delivers a function result through a result jump can bypass the join. For functions in an optimized SCC, `Tailcall3` replaces `JumpExpr(resultLabel, [ApplyExpr])` with the tail `ApplyExpr` when the callee is that function itself or a member rewritten to the SCC dispatcher. The call remains in a switch arm or conditional branch inside the function body, where codegen3 already lowers self-tail and dispatcher calls to loop iterations.

For multi-member SCCs, `rewrite` first changes member tail calls into tail calls to the generated dispatcher. When rewriting a `JumpExpr` to a result continuation, the rewrite unwraps the jump only if the rewritten argument is a tail call to that dispatcher. Single-member self-recursive functions perform the same unwrap for tail self-calls, letting codegen3's existing loop path handle them. Non-recursive tail calls keep the result jump so codegen3 still assigns their value to the join result and returns it.

Alternatives considered:

- Add tail-call handling to codegen3 `JumpExpr` emission. This requires carrying tail continuation context through join and switch emission and duplicates the optimizer's notion of a tail position.
- Generate a dispatcher for single-member SCCs. This adds wrappers and state parameters for functions that codegen3 can already turn into a simple loop once the result jump is lifted.

### Deduplicate and memoize transitive dependency output collection

Add a per-build memo on `BootstrapState` mapping an absolute dependency directory to its unique transitive output files. When `bootstrapWalkImports` reaches a dependency with a verified typed summary, it reuses the memo instead of recursively walking that dependency's imports again. When the memo misses, it walks once, merges the dependency's own files and transitive files into an order-preserving unique list, stores the result, and merges that list into the caller's accumulated output.

Use a set-backed order-preserving append helper so each new path is tested in constant time while first-seen order stays stable. The memo belongs to one build state and must be initialized in every `BootstrapState` constructor. A package's completed output list continues to include all files its compilation depends on. Cache-disabled builds use the same walk without relying on cache records, so their output membership stays equivalent.

Alternatives considered:

- Deduplicate with `bootstrapMergeWrittenPaths` at each append without memoization. The list size becomes bounded, but a shared dependency subtree is still re-expanded through every importer, and repeated linear membership checks keep the cold build slow.
- Skip files already recorded globally. This can leave a package's own completed output list incomplete for later manifest merging and cache-hit paths.

## Risks / Trade-offs

- [A block that returns a parameter is collected as a result continuation when it is not the function result] -> Collect labels only from blocks reached in tail position of the function body, and cover nested matches inside arguments and closures in tests.
- [Lifting a jump around a non-recursive tail call changes codegen3 statement emission and loses the value] -> Lift only when the rewritten argument is a self-tail call or a tail call to the SCC dispatcher, and test non-recursive calls inside match arms.
- [Memoized dependency files become stale if the build state recompiles a dependency with different options] -> Scope the memo to one `BootstrapState`, where options and compiler identity are fixed, and invalidate an entry if that directory is compiled again with new outputs.
- [Cold self-host verification is slow for routine test runs] -> Keep fast unit fixtures for match-tail lowering and diamond dependency graphs, and record the full cold-cache self-host build as an integration verification step.

## Migration Plan

This change modifies compiler internals only, with no source syntax or ABI migration. Regenerate checked-in generated Go files after the `.mygo` compiler sources change. Existing codegen3 cache entries will not be reused because cache keys include compiler identity and options. Reverting the code and regenerated files restores the previous behavior without data migration.
