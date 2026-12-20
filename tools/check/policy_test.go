package main

import (
	"strings"
	"testing"
)

func TestImportPolicy(t *testing.T) {
	for _, tc := range []struct {
		path    string
		allowed bool
	}{
		{"github.com/kitsunium/sdk/internal", false},
		{"github.com/kitsunium/sdk/internal/core", false},
		{"github.com/kitsunium/sdk/framework", false},
		{"github.com/kitsunium/sdk/framework/app", false},
		{"github.com/kitsunium/sdk/pkg/v1/app/cli", false},
		{"github.com/kitsunium/sdk/pkg/v1/net/internal/raw", false},
		{"github.com/kitsunium/sdk/pkg/v1/errs", true},
		{"github.com/kitsunium/sdk/pkg/v1/apple", true},
		{"github.com/kitsunium/framework/internal/app", true},
		{"net/http", true},
	} {
		t.Run(tc.path, func(t *testing.T) {
			code := "//go:build custom\n\npackage client\nimport _ \"" + tc.path + "\"\n"
			err := checkImports("plugin_windows_test.go", []byte(code))
			if (err == nil) != tc.allowed {
				t.Fatalf("allowed=%t, result=%v", tc.allowed, err)
			}
			if !tc.allowed && !strings.Contains(err.Error(), "forbidden SDK dependency") {
				t.Fatal(err)
			}
		})
	}
}

func TestImportSyntax(t *testing.T) {
	if err := checkImports("a.go", []byte("package a\n// import \"github.com/kitsunium/sdk/internal\"\n")); err != nil {
		t.Fatal(err)
	}
	if err := checkImports("b.go", []byte("package a\nimport x \"github.com/kitsunium/sdk/\\x69nternal/x\"\n")); err == nil {
		t.Fatal("escaped private import accepted")
	}
	if err := checkImports("c.go", []byte("package a\nimport (")); err == nil {
		t.Fatal("malformed imports accepted")
	}
}
