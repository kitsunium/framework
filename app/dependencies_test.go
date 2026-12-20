package app_test

import (
	"os/exec"
	"strings"
	"testing"
)

// TestCoreDoesNotLoadProviders follows transitive edges from the public
// package, excluding test helpers. An empty selection must fail as well.
func TestCoreDoesNotLoadProviders(t *testing.T) {
	const root = "github.com/kitsunium/framework"
	cmd := exec.Command("go", "list", "-mod=readonly", "-deps", "-f", "{{if not .Standard}}{{.ImportPath}}{{end}}", ".")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("inspect core imports: %v\n%s", err, out)
	}
	found := false
	for _, name := range strings.Fields(string(out)) {
		if name == root+"/app" {
			found = true
		}
		switch {
		case name == root+"/app", name == root+"/internal/app", name == root+"/internal/app/plug",
			name == root+"/model", strings.HasPrefix(name, root+"/model/internal/"):
			continue
		case strings.HasPrefix(name, "github.com/kitsunium/sdk/"):
			for _, segment := range strings.Split(name, "/") {
				switch segment {
				case "consensus", "quic", "studio", "distribution", "otlp", "docstore":
					t.Errorf("optional SDK package loaded: %s", name)
				}
			}
		default:
			t.Errorf("dependency outside the composition core: %s", name)
		}
	}
	if !found {
		t.Fatal("go list did not inspect the public app package")
	}
}
