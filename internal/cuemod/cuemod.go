// Package cuemod embeds the phantom CUE module that execuetion overlays
// onto the consuming repo's .github/workflows/ directory, together with the
// dependencies that module declares, see VENDOR.md.
package cuemod

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"strings"

	"cuelang.org/go/mod/modfile"
	"cuelang.org/go/mod/module"
)

// FS holds the phantom module's cue.mod/module.cue.
//
//go:embed cue.mod
var FS embed.FS

// depsFS holds one unmodified copy of each dependency, at
// deps/<module path without major version>/.
//
//go:embed all:deps
var depsFS embed.FS

// ModulePath is where the phantom module file lives inside FS.
const ModulePath = "cue.mod/module.cue"

// Module parses the embedded phantom module file.
func Module() (*modfile.File, error) {
	data, err := FS.ReadFile(ModulePath)
	if err != nil {
		return nil, err
	}
	return modfile.Parse(data, ModulePath)
}

// Registry serves the phantom module's dependencies from the copies
// embedded in the binary, so loading never touches the network. Each
// dependency is a module in its own right and keeps the language version
// its own module file declares.
//
// The CUE loader insists that a fetched module lives at an OS path, so the
// registry claims one under root that does not exist on disk; Files returns
// the content to overlay there.
type Registry struct {
	root string
	// versions maps a module path with major version
	// (cue.dev/x/githubactions@v0) to the one version embedded.
	versions map[string]string
}

// NewRegistry builds a Registry for exactly the dependencies the embedded
// module file declares. root is the absolute directory the dependencies
// pretend to be extracted into.
func NewRegistry(root string) (*Registry, error) {
	mf, err := Module()
	if err != nil {
		return nil, err
	}
	versions := make(map[string]string, len(mf.Deps))
	for mpath, dep := range mf.Deps {
		versions[mpath] = dep.Version
	}
	return &Registry{root: root, versions: versions}, nil
}

// embedDir returns the embedded directory holding mv, or an error when mv
// is not one of the embedded dependencies.
func (r *Registry) embedDir(mv module.Version) (string, error) {
	if r.versions[mv.Path()] != mv.Version() {
		return "", fmt.Errorf("module %s is not embedded in execuetion", mv)
	}
	return path.Join("deps", mv.BasePath()), nil
}

// osDir is where mv pretends to live on disk.
func (r *Registry) osDir(mv module.Version) string {
	return filepath.Join(r.root, filepath.FromSlash(mv.BasePath())+"@"+mv.Version())
}

// Files returns every embedded dependency file keyed by the OS path it
// pretends to live at, for use as a loader overlay.
func (r *Registry) Files() (map[string][]byte, error) {
	files := make(map[string][]byte)
	for mpath, version := range r.versions {
		mv, err := module.NewVersion(mpath, version)
		if err != nil {
			return nil, err
		}
		dir, err := r.embedDir(mv)
		if err != nil {
			return nil, err
		}
		err = fs.WalkDir(depsFS, dir, func(name string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			data, err := depsFS.ReadFile(name)
			if err != nil {
				return err
			}
			rel := strings.TrimPrefix(name, dir+"/")
			files[filepath.Join(r.osDir(mv), filepath.FromSlash(rel))] = data
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("embedded module %s: %w", mv, err)
		}
	}
	return files, nil
}

// ModFile implements modconfig.Registry.
func (r *Registry) ModFile(_ context.Context, mv module.Version) (*modfile.File, error) {
	dir, err := r.embedDir(mv)
	if err != nil {
		return nil, err
	}
	name := path.Join(dir, ModulePath)
	data, err := depsFS.ReadFile(name)
	if err != nil {
		return nil, err
	}
	return modfile.Parse(data, name)
}

// rootedFS is an embedded dependency that reports the OS path it pretends
// to live at.
type rootedFS struct {
	fs.FS

	root string
}

// OSRoot implements module.OSRootFS.
func (f rootedFS) OSRoot() string { return f.root }

// Fetch implements modconfig.Registry.
func (r *Registry) Fetch(_ context.Context, mv module.Version) (module.SourceLoc, error) {
	dir, err := r.embedDir(mv)
	if err != nil {
		return module.SourceLoc{}, err
	}
	sub, err := fs.Sub(depsFS, dir)
	if err != nil {
		return module.SourceLoc{}, err
	}
	return module.SourceLoc{FS: rootedFS{FS: sub, root: r.osDir(mv)}, Dir: "."}, nil
}

// ModuleVersions implements modconfig.Registry.
func (r *Registry) ModuleVersions(_ context.Context, mpath string) ([]string, error) {
	if v, ok := r.versions[mpath]; ok {
		return []string{v}, nil
	}
	return nil, nil
}
