package main

import (
	"strings"
	"testing"
)

func TestTestEvents(t *testing.T) {
	const (
		start   = `{"Action":"start","Package":"example.org/a"}`
		passed  = `{"Action":"pass","Package":"example.org/a","Test":"TestReal"}`
		end     = `{"Action":"pass","Package":"example.org/a"}`
		skipped = `{"Action":"skip","Package":"example.org/a","Test":"TestSkipped"}`
	)
	if err := checkTests(strings.NewReader(start + passed + end)); err != nil {
		t.Fatal(err)
	}
	for _, events := range []string{
		"", start + end, start + passed, start + passed + skipped + end,
		start + passed + end + "{", passed + end, start + passed + `{"Action":"fail"}` + end,
		start + start + passed + end, start + passed + end + start + end,
	} {
		if err := checkTests(strings.NewReader(events)); err == nil {
			t.Errorf("accepted incomplete report %q", events)
		}
	}
}
