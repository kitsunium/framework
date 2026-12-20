package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func put(t *testing.T, root, name, content string) {
	t.Helper()
	full := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func fixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	put(t, dir, "LICENSE", "test license")
	put(t, dir, "go.mod", "module "+framework+"\n\ngo 1.27.5\n")
	return dir
}

func TestInventory(t *testing.T) {
	dir := fixture(t)
	put(t, dir, "tools/demo/go.mod", "module "+framework+"/tools/demo\ngo 1.27.5\n")
	put(t, dir, "providers/mail/go.mod", "module "+framework+"/providers/mail\ngo 1.27.5\nrequire example.org/mail v1.0.0\n")
	put(t, dir, "providers/mail/LICENSE", "test license")
	if err := inventory(dir, true); err != nil {
		t.Fatal(err)
	}
	if err := inventory(dir, false); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "design", "modules.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	expected := "kind\tdirectory\tmodule\tgo\nproduction\t.\t" + framework + "\t1.27.5\n" +
		"production\tproviders/mail\t" + framework + "/providers/mail\t1.27.5\n" +
		"auxiliary\ttools/demo\t" + framework + "/tools/demo\t1.27.5\n"
	if string(data) != expected {
		t.Errorf("unexpected manifest:\n%s", data)
	}
	put(t, dir, "e2e/go.mod", "module "+framework+"/e2e\ngo 1.27.5\n")
	if err := inventory(dir, false); err == nil || !strings.Contains(err.Error(), "differs") {
		t.Errorf("missed new module: %v", err)
	}
}

func TestCandidateRejections(t *testing.T) {
	for _, tc := range []struct{ name, path, content, want string }{
		{"private import", "provider_linux.go", "package p\nimport _ \"github.com/kitsunium/sdk/internal/x\"", "forbidden SDK"},
		{"old facade", "demo_custom_test.go", "//go:build custom\n\npackage p\nimport _ \"github.com/kitsunium/sdk/framework/app\"", "forbidden SDK"},
		{"local replacement", "go.mod", "module " + framework + "\ngo 1.27.5\nreplace (\nexample.org/a => ../other\n)\n", "replace directives"},
		{"nested replacement", "tools/demo/go.mod", "module " + framework + "/tools/demo\ngo 1.27.5\nreplace example.org/a => /tmp/other\n", "replace directives"},
		{"vendor in core", "go.mod", "module " + framework + "\ngo 1.27.5\nrequire example.org/vendor v1.0.0\n", "separate provider"},
		{"module path", "go.mod", "module example.org/unrelated\ngo 1.27.5\n", "want module"},
		{"license", "LICENSE", "", "needs LICENSE"},
		{"key", "keys/client.pem", "synthetic", "restricted file"},
		{"workspace", "go.work", "go 1.27.5", "local-only"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := fixture(t)
			put(t, dir, tc.path, tc.content)
			_, err := inspect(dir)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q, got %v", tc.want, err)
			}
		})
	}
}
