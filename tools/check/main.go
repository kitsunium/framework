// Command check verifies import and module boundaries independently of the
// application dependency graph.
//
//go:generate go run . -root ../.. -write
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	root := flag.String("root", "", "repository root")
	write := flag.Bool("write", false, "regenerate the module manifest")
	tests := flag.Bool("tests", false, "validate go test -json on stdin")
	flag.Parse()
	var err error
	switch {
	case *tests && !*write && *root == "":
		err = checkTests(os.Stdin)
	case !*tests && *root != "":
		err = inventory(*root, *write)
	default:
		flag.Usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func inventory(root string, write bool) error {
	data, err := inspect(root)
	if err != nil {
		return err
	}
	path := filepath.Join(root, "design", "modules.tsv")
	if write {
		if err = os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return err
		}
		return os.WriteFile(path, data, 0644)
	}
	previous, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if !bytes.Equal(previous, data) {
		return fmt.Errorf("%s differs from module files, run make generate", path)
	}
	return nil
}
