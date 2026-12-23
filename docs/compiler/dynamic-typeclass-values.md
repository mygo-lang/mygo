# Dynamic typeclass values

MyGO can package values implementing the same typeclass interface into one
runtime type. The compiler generates ordinary Go wrapper types, package-level
adapters for supported `impl` methods, and caller-side construction and
dispatch functions. This feature adds no MyGO syntax and leaves static `using`
dispatch unchanged.

For an interface named `Show`, a caller with a dependency on `backend` can use
generated functions like these:

```mygo
let first = MygoDynamicShowFromBackendWidgetShow(widget)
let second = MygoDynamicShowFromBackendGadgetShow(gadget)
let values: Slice[MygoDynamicShow] = [first, second]
let names = values.Map(func(value: MygoDynamicShow) -> String
  MygoDynamicShowCallShow(value)
end)
```

The compiler derives constructor names from the interface, producer package,
and `impl` name. Each constructor records the selected implementation with the
payload. The generated method function dispatches through that identity and
references the producer's adapter directly. The interface wrapper type is
shared by all concrete implementations of that interface.

Dynamic methods can use the packaged payload for one hidden-type parameter.
Methods that need a second hidden-type value or pass the hidden type through a
callback are not exposed dynamically. Generic methods are emitted as ordinary
generic caller-side functions and pass the caller's type arguments to the
producer adapter when the adapter ABI supports them.

Both codegen2 and codegen3 emit the producer adapters and the consumer-side
`zz_mygo_dynamic.gen.go` file from the same metadata contract. The consumer file
contains the interface alias, per-implementation constructor wrappers, and
dispatch functions such as `MygoDynamicShowCallShow`. Codegen3 writes it to the
build/cache output and includes it in manifests, overlays, and cache entries,
so no generated metadata or dynamic API file is written beside `.mygo`
sources. Cold and warm codegen3 builds produce identical generated Go, and a
dependency metadata change invalidates the consumer's dynamic API output.

## Compiled dependencies

Each compiled MyGO package emits `zz_mygo_metadata.gen.go`. Its delimited JSON
metadata is stored in Go source comments and describes exported MyGO
declarations, imports, `impl` declarations (inherent, named typeclass, and
anonymous default forms with their method signatures), implementation
identities, adapter symbols, and generated-source digests. Callers read this
metadata while compiling and can adopt an implementation package without its
`.mygo` files or recompiling that package. The metadata schema version is
checked when the file is read; metadata produced by an incompatible compiler
is rejected with the dependency and version requirement instead of silently
losing declared methods.

Distribute the generated `.gen.go` sources, including the metadata file, with
the package. Go archives do not retain source comments, so binary-only
dependencies cannot provide this metadata and are not supported for dynamic
dispatch.
