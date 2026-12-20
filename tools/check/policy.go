package main

import (
	"fmt"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
)

const (
	framework = "github.com/kitsunium/framework"
	sdk       = "github.com/kitsunium/sdk"
)

// within checks a path component, so a restriction on app does not match apple.
func within(path, root string) bool {
	return path == root || strings.HasPrefix(path, root+"/")
}

// checkSDK applies to direct imports. SDK implementation packages may still
// occur transitively behind a public primitive.
func checkSDK(path string) error {
	if !within(path, sdk) {
		return nil
	}
	if !strings.HasPrefix(path, sdk+"/pkg/v1/") || within(path, sdk+"/pkg/v1/app") || strings.Contains(path+"/", "/internal/") {
		return fmt.Errorf("forbidden SDK dependency %q", path)
	}
	return nil
}

// checkImports reads even files excluded by build tags, including tests and
// generators. Parsing Go syntax avoids matching text in comments or strings.
func checkImports(name string, src []byte) error {
	file, err := parser.ParseFile(token.NewFileSet(), name, src, parser.ImportsOnly)
	if err != nil {
		return err
	}
	for _, imp := range file.Imports {
		path, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			return err
		}
		if err = checkSDK(path); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	return nil
}
