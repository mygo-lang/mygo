# Design

## Context

The runtime environment used during expression inference is a persistent chain.
`Env.Put` adds a binding to the current local batch while it holds fewer than 16
entries, then seals that batch and starts a new layer whose `Parent` is the previous
`Env`. A function with N bindings therefore spans about N/16 layers. `Env.Get` checks
the local batch and recurses through `Parent.value()` on a miss, so a name bound at
the base of the chain costs a walk proportional to the layer count. The binding-heavy
benchmark references a parameter from every body statement, which triggers that walk
on every binding. See proposal.md for the measured growth.

`composeSubst` folds a statement substitution into the block accumulator once per
statement in `inferBlockItems`. When both sides are non-empty it rebuilds the ordered
entry list through `substEntriesInLookupOrder` and `appendSubstEntries`, which copies
every accumulated entry each call. The accumulator grows with the statement count, so
the fold is quadratic in block length even though each step binds few variables.

Constraints that any fix must keep. `Env`, `BatchBindings.Index`, and `Subst.Index` are
shared value structures, and the Go maps behind `Index` are reference types. Sibling
inference branches share a parent layer and must stay independent, so a fix must not
mutate a map reachable from more than one live `Env`. Newest-first precedence,
shadowing, type-level versus value-level resolution, substitution lookup priority, and
byte-identical generated output are all fixed by the existing spec.

## Goals / Non-Goals

**Goals.**
- Make a single name lookup cost, in expectation, the number of layers that hold the
  name rather than the total layer depth.
- Make the per-statement substitution fold cost the entries that actually change, not
  the whole accumulated list.
- Keep the value model immutable across sibling branches.

**Non-Goals.**
- Changing the unification algorithm, occurs check, or generalization rules.
- Reducing the per-binding allocation constant or the wide `ast2.Expr` copy cost.
- Replacing the canonical value representation from the codegen3 representation tasks.

## Decisions

### Decision 1: Memoize ancestor-chain resolution per Env layer

Each `Env` layer carries two memo maps: `Memo` caches the result of resolving a
value-level name through that layer's `Parent` chain, and `TypeMemo` caches the
type-level self-typed lookup used by `envSelfTypedScheme`. `GetBatchOrParent` checks
the layer's own `Entry` and `Batch` first, then consults `Memo` only on a miss and
fills it with the ancestor result. `envSelfTypedSchemeParent` applies the same pattern
with `TypeMemo`.

The cache stays correct under sharing because a layer's `Parent` chain never changes.
Prepends inside one local batch keep the same `Parent`, so they share the same memo
maps. Sealing a full batch starts a fresh memo for the new layer. Sibling branches
built from a shared layer therefore only cache resolutions of their common ancestor
chain, never a branch-local binding. A cached entry is consulted only after the
current layer's own batch misses, so a newly prepended shadowing binding (or a new
declaration inserted into the predeclaration overlay) always wins before the cache is
read.

The alternative was a per-layer flattened map copied from the parent's flattened map
at seal time. Copying grows by the whole ancestor count on every seal, so building the
maps is itself quadratic and of the same order as the walk it replaces. Memoizing only
the names actually looked up touches at most one entry per (layer, name) pair and turns
every repeated base-scope lookup into a constant number of map reads.

### Decision 2: Keep an owned flat block accumulator instead of folding composeSubst

Block inference always enters through `inferBlock` or `inferTypedBlock` with
`emptySubst`, and the accumulator is threaded linearly through the statement loop. The
two block loops now carry a `substAccumulator` holding the accumulated `Entries`,
their first-occurrence `Index`, and `MaxID`. Each statement appends its lookup-order
entries into the accumulator's own map, and the final `Subst` is materialized once
when the block ends. The resulting entry order, index, and priority match repeated
`composeSubst` flattening, while a step touches only the new statement's bindings.

`composeSubst` keeps its current flatten path and empty-side short circuit. Linking
composed substitutions as fallback layers would move the quadratic cost into
`substGet`, where a miss walks the growing chain, and would reopen the shared-DAG
walk that the existing comment documents for `examples/parsec/json`. The owned
accumulator gives the finished block a single indexed layer, so lookups stay constant
time and no DAG is formed.

## Risks / Trade-offs

- A shared memo could observe a branch-local binding or return a stale shadowed
  resolution. Mitigation: cache only the `Parent`-chain result, check the layer's own
  batch first, and keep a recursive oracle test plus sibling-isolation and shadowing
  fixtures.
- The owned accumulator is safe only because block inference starts from an empty
  substitution and extends one linear accumulator. Mitigation: keep the block entry
  points fixed, compare accumulated results against repeated `composeSubst` flattening,
  and gate on the differential corpus plus a byte-identical fixed-point sync.
- Precedence drift between the memo and the recursive walk, or between the accumulator
  and `composeSubst`. Mitigation: keep the recursive lookup oracle and the
  compose-equivalence fixtures, and verify byte-identical generated Go after sync.

## Migration Plan

No external behavior or data changes. Land each decision as its own step behind the
benchmark gate, regenerate the `zz_*.gen.go` files through the bootstrap pipeline after
each edit, and confirm the repository syncs to a byte-identical fixed point. Roll back by
reverting the affected `.mygo` source and its regenerated files.

## Open Questions

- The local-batch width of 16 and the local-batch linear-scan cutoff were left
  unchanged. The memo makes lookup cost flat with respect to chain depth, so tuning the
  width is no longer required for the spec's scaling requirement.
