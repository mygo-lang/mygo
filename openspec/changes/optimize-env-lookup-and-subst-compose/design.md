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

### Decision 1: Absorb sealed local batches into a flattened scope index

Each `Env` layer keeps, beside its own local batch, a lazily built flattened name
index that also covers imported and sealed ancestor batches. A `Get` miss in the local
batch first probes that flattened index, and only walks the parent chain for the
unsealed local batches between the current layer and the absorbed ancestor. The index
is built at most once per layer and is never mutated after another layer shares it,
which preserves sibling independence. This keeps `Env` immutable in the same way the
current batch `Index` already is.

The alternative is a mutable per-`Env` resolution cache keyed by name. It resolves the
chain walk directly but stores mutable state on a value shared through `Ref`, so a
cache write from one sibling could become visible to another. A second alternative is
full eager flattening on every `Put`, which is O(1) lookup but makes `Put` itself
quadratic. Absorbing only sealed layers keeps `Put` bounded and amortizes the walk.

The flattened index must copy entries, not alias ancestor maps, because shadowing
requires that a nearer binding wins. First-occurrence-wins on insertion in newest-first
order reproduces the current `Get` result exactly.

### Decision 2: Fold substitutions through the persistent fallback with path-local dedup

`composeSubst` keeps its current empty-side short circuit. For the non-empty case it
links the two substitutions as fallback layers and relies on `substGet` to resolve
through the `Fallbacks` chain instead of flattening entries up front. The existing
occurs-check code already uses a path-local visited set rather than copying the
substitution per hop, and the same idea applies to compose. The flatten-and-rebuild
path stays available for the cases that must present a single materialized layer, so
observable `substGet` priority is unchanged.

The alternative considered is to keep eager flattening but cap the accumulated layer
size, flushing to a map after a threshold, mirroring the local batch of 16. That bounds
a single compose but still rebuilds on flush. The fallback-link approach avoids the
rebuild entirely for the common statement fold, where the next layer references the
prior one rather than merging into it.

## Risks / Trade-offs

- A lazily built flattened index could be mutated after sharing and leak across
  siblings. Mitigation: build the index into a fresh map on first use per layer, store
  it behind an `Option` that is only written once, and add a sibling-isolation test
  that infers two branches from a shared ancestor and checks both results.
- Linking substitutions through `Fallbacks` reintroduces a chain that a miss must walk.
  Mitigation: keep the visited-set resolution and bound the fallback depth the same way
  the local batch caps layer width; verify with the binding and declaration benchmarks
  that allocation and time both stay linear.
- Precedence drift between the flattened index and the live chain walk. Mitigation: keep
  the current recursive `envFreeVarsWalk` style oracle as an equivalence test, and gate
  on the differential corpus plus a byte-identical fixed-point sync.

## Migration Plan

No external behavior or data changes. Land each decision as its own step behind the
benchmark gate, regenerate the `zz_*.gen.go` files through the bootstrap pipeline after
each edit, and confirm the repository syncs to a byte-identical fixed point. Roll back by
reverting the affected `.mygo` source and its regenerated files.

## Open Questions

- Whether to tune the local-batch width of 16 alongside this change or leave it fixed.
  Either choice keeps the specs and task breakdown the same, so it can be settled during
  implementation from the benchmark shape.
