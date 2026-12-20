package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// Use the same parser as the Go toolchain for quoted paths, grouped directives
// and version-specific replacements.
type moduleFile struct {
	Module  struct{ Path string }
	Go      string
	Require []struct {
		Path     string
		Indirect bool
	}
	Replace []json.RawMessage
}

func readModule(dir string) (moduleFile, error) {
	var mod moduleFile
	cmd := exec.Command("go", "mod", "edit", "-json")
	cmd.Dir = dir
	data, err := cmd.CombinedOutput()
	if err != nil {
		return mod, fmt.Errorf("%s/go.mod: %w: %s", dir, err, data)
	}
	if err := json.Unmarshal(data, &mod); err != nil {
		return mod, err
	}
	return mod, nil
}

func moduleKind(rel string) string {
	switch strings.Split(rel, "/")[0] {
	case "tools", "e2e", "examples", "tests":
		return "auxiliary"
	default:
		return "production"
	}
}

func checkModule(rel string, mod moduleFile) error {
	want := framework
	if rel != "." {
		want += "/" + rel
	}
	if mod.Module.Path != want {
		return fmt.Errorf("%s: want module %s, got %s", rel, want, mod.Module.Path)
	}
	if mod.Go == "" {
		return fmt.Errorf("%s: missing Go version", rel)
	}
	if len(mod.Replace) > 0 {
		return fmt.Errorf("%s: replace directives are not allowed in candidates", rel)
	}
	for _, dep := range mod.Require {
		// A public primitive may itself need the SDK's private module.
		if dep.Indirect {
			continue
		}
		if err := checkSDK(dep.Path); err != nil {
			return fmt.Errorf("%s: %w", rel, err)
		}
		if rel == "." && !within(dep.Path, sdk) {
			return fmt.Errorf("isolate %s in a separate provider module", dep.Path)
		}
	}
	return nil
}

// inspect uses the tree that a contributor is about to submit. A new module
// must participate even before it has an entry in the checked-in inventory.
func inspect(root string) ([]byte, error) {
	var modules []string
	err := filepath.WalkDir(root, func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		base := entry.Name()
		if base == ".git" {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.Type()&fs.ModeSymlink != 0 {
			return fmt.Errorf("unexpected symlink %s", name)
		}
		if err := checkContent(base); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if entry.IsDir() {
			return nil
		}
		if base == "go.mod" {
			rel, err := filepath.Rel(root, filepath.Dir(name))
			if err != nil {
				return err
			}
			rel = filepath.ToSlash(rel)
			if strings.ContainsAny(rel, " \t\r\n") {
				return fmt.Errorf("unsafe module directory %q", rel)
			}
			modules = append(modules, rel)
		}
		if strings.HasSuffix(base, ".go") {
			src, err := os.ReadFile(name)
			if err != nil {
				return err
			}
			return checkImports(name, src)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if !slices.Contains(modules, ".") {
		return nil, fmt.Errorf("root go.mod missing")
	}
	slices.Sort(modules)
	var buf bytes.Buffer
	buf.WriteString("kind\tdirectory\tmodule\tgo\n")
	for _, rel := range modules {
		dir := filepath.Join(root, rel)
		mod, err := readModule(dir)
		if err != nil {
			return nil, err
		}
		if err = checkModule(rel, mod); err != nil {
			return nil, err
		}
		if moduleKind(rel) == "production" {
			notice, err := os.ReadFile(filepath.Join(dir, "LICENSE"))
			if err != nil || len(bytes.TrimSpace(notice)) == 0 {
				return nil, fmt.Errorf("%s: production module needs LICENSE", rel)
			}
		}
		fmt.Fprintf(&buf, "%s\t%s\t%s\t%s\n", moduleKind(rel), rel, mod.Module.Path, mod.Go)
	}
	return buf.Bytes(), nil
}

// Keep local workspace state, credentials and build artifacts out of sources
// even when their paths are not selected by a particular Go build.
func checkContent(name string) error {
	switch name {
	case "go.work", "go.work.sum", "vendor", "terraform.tfvars", "id_rsa", "id_ed25519", "id_ecdsa", "id_dsa":
		return fmt.Errorf("local-only content")
	}
	lower := strings.ToLower(name)
	if lower == ".env" || strings.HasPrefix(lower, ".env.") {
		return fmt.Errorf("environment file")
	}
	for _, suffix := range []string{".key", ".pem", ".tfstate", ".test", ".exe", ".o", ".a"} {
		if strings.HasSuffix(lower, suffix) {
			return fmt.Errorf("restricted file suffix %s", suffix)
		}
	}
	return nil
}
