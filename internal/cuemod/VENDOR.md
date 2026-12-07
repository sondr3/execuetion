# Vendored CUE dependencies

This directory is embedded into the binary. `cue.mod/module.cue` is the
phantom module overlaid onto the consuming repo's `.github/workflows/`
directory at load time; `deps/` holds an unmodified copy of every dependency
it declares.

Dependencies are real CUE modules, resolved through an in-memory registry
(`Registry` in `cuemod.go`) rather than the network. Each one keeps its own
`cue.mod/module.cue`, and with it the language version it was written for —
so the phantom module's language version can move ahead of its dependencies.
Do not edit anything under `deps/`.

| Module                    | Version |
| ------------------------- | ------- |
| `cue.dev/x/githubactions` | v0.13.0 |

## Updating a dependency

1. In a scratch directory: `cue mod init scratch.example && cue mod get cue.dev/x/githubactions@latest`
2. Force extraction by evaluating a file that imports it: `cue eval`
3. Replace `deps/cue.dev/x/githubactions/` with the full contents of
   `$CUE_CACHE_DIR/mod/extract/cue.dev/x/githubactions@<version>/`
   (macOS default: `~/Library/Caches/cue/mod/extract/...`), its nested
   `cue.mod/` included.
4. Update the version in `deps:` in `cue.mod/module.cue` and in the table above.
5. Run `execuetion --init` and regenerate all workflows in the same PR —
   schema updates may reformat output.
