package main

import (
	"encoding/json"
	"fmt"
	"io"
)

// checkTests requires both a completed package and an executed test. A Go
// command that succeeds because nothing matched is not a qualification.
func checkTests(input io.Reader) error {
	decoder := json.NewDecoder(input)
	passed := 0
	pending := map[string]int{}
	for {
		var event struct{ Action, Package, Test string }
		err := decoder.Decode(&event)
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		switch event.Action {
		case "start":
			if _, exists := pending[event.Package]; exists || event.Package == "" {
				return fmt.Errorf("invalid test package start %q", event.Package)
			}
			pending[event.Package] = 0
		case "skip", "fail", "build-fail":
			return fmt.Errorf("%s %s: %s", event.Package, event.Test, event.Action)
		case "pass":
			count, started := pending[event.Package]
			if !started {
				return fmt.Errorf("unexpected pass for %s", event.Package)
			}
			if event.Test != "" {
				passed++
				pending[event.Package]++
			} else if count == 0 {
				return fmt.Errorf("no tests executed for %s", event.Package)
			} else {
				delete(pending, event.Package)
			}
		}
	}
	if passed == 0 || len(pending) > 0 {
		return fmt.Errorf("incomplete test run: %d passed, %d unfinished packages", passed, len(pending))
	}
	fmt.Printf("Passed %d individual test events, none skipped\n", passed)
	return nil
}
