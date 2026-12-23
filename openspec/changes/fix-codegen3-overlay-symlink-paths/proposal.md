# Proposal

## Why

On machines where the working directory contains a symbolic link (for example `/data/xyh/...` resolving to `/zfs-single/data/xyh/...`), `mygo --codegen3 build ./cmd/sendpulse-api-gateway` fails with `no Go files in .../cmd/sendpulse-api-gateway` because the generated overlay comes out empty. The build works when the same module is entered through its physical path, so the failure depends on how the path was spelled rather than on the source.

## What Changes

- Manifest records and overlay keys for in-module packages use paths consistent with the logical module root the Go toolchain is invoked from, so packages reached through a symbolic link are still overlaid.
- Package containment checks still resolve symlinks before deciding whether a package belongs to the module, so an escape through a symbolic link stays rejected.
- Add regression coverage that builds an overlay for a module addressed through a symbolic link and asserts the overlay contains entries for its generated files.

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `bootstrap-codegen3`: the requirement covering generated output outside the source tree gains explicit path handling for modules reached through symbolic links.

## Impact

`internal/mygo/compiler/api.go` (`codegen3ManifestDirectory`, `codegen3PackageOutputLocation`, `verifyContainedOutputPath`), `internal/mygo/compiler/codegen3_cache.mygo` (`codegen3OverlayFromManifest`), and codegen3 build tests under `internal/mygo/compiler`.
