// CUE requires a dot in the first path element, so plain "execuetion" is
// not a legal module path. The name is phantom either way: nothing ever
// resolves it through a registry.
module: "execuetion.dev"
language: {
	version: "v0.18.0"
}
// Served from the copy embedded in the binary (see VENDOR.md), never from
// a real registry.
deps: {
	"cue.dev/x/githubactions@v0": {
		v:       "v0.13.0"
		default: true
	}
}
