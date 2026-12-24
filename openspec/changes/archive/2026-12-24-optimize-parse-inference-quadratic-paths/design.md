# Design

## Context

See proposal.md for motivation and the measured baseline. The constraints that
shape the approach:

- The hot code is written in MyGO and compiled by the previously built compiler.
  Every edit regenerates zz_*.gen.go and reboots the pipeline, and a change is
  only accepted once a second sync reproduces the first byte for byte.
- MyGO slices alias their backing array. The comment on cstElementSlice records
  that a sub-slice shares storage with its source, so appending into a borrowed
  view overwrites live elements. Any concatenation fix has to respect this.
- Env is a persistent lexical environment. Env.Put batches local bindings into
  groups of at most 16 and pushes a new parent layer past that, which keeps Put
  cheap but makes Get walk a chain that grows with the binding count.
- The mutual-tailcall trampoline now accepts a component whose members differ in
  parameter lists, so the lexer keeps its recursive shape when a parameter is
  added or removed.

## Goals / Non-Goals

**Goals:**

- Remove the quadratic assembly in typed declaration positions, CST element
  grouping, and declaration-name collection.
- Make predeclaration name lookup constant per name without changing lookup
  precedence, shadowing, or exported environment order.
- Read each lexer token's text from its source span in one slice.
- Keep every diagnostic, inferred type, typed AST, CST byte, and generated Go
  file unchanged.

**Non-Goals:**

- Redesigning the persistent local Env used during expression inference. The
  main loop already merges each file's declarations into one batch, so its
  lookups are shallow; only the predeclaration fold builds a deep chain.
- The lexer's per-token enum boxing and slice growth. These are constant-factor
  allocation, not superlinear cost, and are revisited only if a fresh profile
  shows they dominate after this change.
- Changing the Hindley-Milner algorithm, unification, or the trampoline generator.

## Decisions

### Typed declaration positions fill an accumulator in source order

typedDeclarationPositions currently recurses on the tail and then Prepends the
head position, copying the whole accumulated list per declaration. The fix walks
the declarations once with an index and an output accumulator, appending each
non-import position in source order. This matches the index-filled assembly the
previous change applied to inferDeclsAt.

Alternative considered: keep the recursion and Append instead of Prepend, then
reverse. Rejected because it adds a reversal pass and still threads a growing
list; index-fill is simpler and keeps the order directly.

### CST concatenation keeps fresh storage; the grouping loops own their accumulator

joinCstElements round-trips both slices through a linked List and back, allocating
a Cons per element. It becomes a direct concatenation that copies the left elements
and appends the right ones into fresh storage, preserving the current fresh-slice
semantics that the aliasing hazard requires. This removes the per-element List
allocation at all of its call sites.

The three grouping loops (functionBodyStatementsFrom, syntaxTypeRunsFrom, and
groupTopLevelDeclarations) each combine a growing output with the next run via
joinCstElements, which is quadratic even with a cheaper join. They instead extend
an owned accumulator by appending the run's elements one at a time. The accumulator
starts empty and is used linearly, so Go's geometric append growth makes the total
cost proportional to the element count. groupTopLevelDeclarations is a right-fold
today and becomes a left-fold with the same accumulator.

Alternatives considered:

- Implement join as append(left, right...). Rejected: it can reuse left's backing
  array and overwrite live source elements, the exact hazard cstElementSlice warns
  about.
- Leave the loops on join and only cheapen join. Rejected: the output is still
  copied per run, so the flat-block case stays quadratic.

### Declaration names deduplicate through a map index

appendUniqueName scans the accumulated names with a Fold for every new name.
sourceDeclNames and its helpers thread a map of seen names alongside the output
slice, appending a name only when it is non-empty and absent. First-occurrence
order is unchanged because the output slice is still built in order; the map only
answers membership.

Alternative considered: a Set. The map is already the indexed collection in use
and carries the same membership semantics, so no new abstraction is needed.

### Predeclaration builds one indexed batch owned by the fold

predeclareFunctionsWithState calls envPut per declaration, so a single file with
n declarations builds a chain of about n/16 layers. Every signature resolution and
every declaredEnvEntries lookup walks that chain, which is the quadratic cost.

The fold instead creates one fresh BatchBindings on entry and owns it for the
whole pass. Each declaration appends its entry to the batch's Entries, sets the
name in the batch's Index (newest wins, matching newest-first lookup), and unions
the entry's free variables into the batch's cached FreeVars. Signature resolution
reads this batch's Index in constant time and falls back to the base import
environment, which is shallow. At the end of the pass the Entries are reversed to
newest-first so ToSlice order is unchanged, and the batch is attached as a single
layer. declaredEnvEntries then reads a shallow environment, so it too becomes
linear.

The ownership invariant is what makes in-place mutation safe: the batch is created
fresh per predeclare invocation, the fold is a linear tail-recursive walk with no
sibling branches, and the base environment below it is never touched. No other live
Env references the batch until the pass finalizes it.

Alternatives considered:

- Thread a separate mutable overlay through typeFromASTInEnvWithParams and the
  marker and self-typed lookups. Rejected: it touches many functions and duplicates
  the lookup precedence logic.
- Periodically flatten the deep chain back into one batch. Rejected: each flatten
  is O(n) and the chain regrows, reintroducing repeated linear work.
- Raise or remove the 16-entry cap. Rejected: Env.Put prepends to Entries and
  rebuilds the Index per step, so a large batch makes each Put linear and the fold
  quadratic again.

The newest-wins Index matches the existing localBatchIndex behavior within a batch,
and envSelfTypedScheme already consults only the batch Index before descending, so
collapsing the chain preserves its resolution order. predeclareImplMethods runs
after the pass and adds its own entry layers on top; it is unchanged.

### Lexer token text is sliced from the source at emit

The scanner threads a raw string and appends one byte per step, which copies the
token text repeatedly. Because the scanners consume a contiguous byte range, the
accumulated raw always equals input[start.Offset : state.Offset]. The fix drops the
raw parameter and slices that span once at emit. sourceSliceOrEOF uses the byte
index (StringByteIndex), and Index and Offset advance by bytes, so the span is a
byte span. The triple-quoted close appends exactly the three bytes it consumes, so
the equality holds there too. The recursive shape and the trampoline are kept; the
component's parameter lists change and the heterogeneous trampoline absorbs that.

Alternative considered: keep raw but accumulate into a builder. Rejected: it still
allocates per step, while offset slicing is zero-copy until the single emit slice.

## Risks / Trade-offs

| Risk | Mitigation |
|---|---|
| In-place batch mutation leaks across sibling inference branches | Fresh batch per fold, linear fold with no branching, plus a sibling-branch isolation test and the differential corpus |
| Reversing Entries wrong changes exported environment order | Reverse once at finalize and assert ToSlice order against the pre-change compiler on shadowing and duplicate-name fixtures |
| Concatenation aliases a live backing array and corrupts the CST | Fresh storage in join, owned accumulators in the loops, lossless and formatter idempotence tests |
| Lexer span differs from the old raw on multibyte input or EOF | Byte-index confirmation, a token-text equality test across the corpus, and the malformed-source diagnostics test |
| Removing a lexer parameter breaks the trampoline component | Regenerate, assert the trampoline symbol is present, and run the flat-file stack regression |
| Regenerated Go drifts from the fixed point | Two consecutive syncs must be byte-identical; git diff shows only intended files |

## Migration Plan

Format the edited .mygo sources, regenerate the affected zz_*.gen.go, rebuild the
CLI, and sync the repository twice to confirm the fixed point. Run the parser2,
typeinference2, and compiler suites plus go build ./.... Rollback is a revert of the
.mygo edits followed by regeneration; no on-disk format or cache changes are
involved.

## Open Questions

After the fixes, a fresh profile decides whether the lexer's constant-factor
allocation (enum boxing and slice growth) still dominates wall time. If it does, a
separate change addresses it; that does not alter the specs or the approach here.
