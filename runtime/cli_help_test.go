package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestCLIHelpDiscovery(t *testing.T) {
	for _, args := range [][]string{{"--help"}, {"-h"}} {
		var out bytes.Buffer
		if !printCLIHelp(&out, args) || !strings.Contains(out.String(), "engineering verify") {
			t.Fatalf("root help missing for %v", args)
		}
	}
	for _, entry := range cliHelpEntries {
		command := strings.Fields(entry.usage)[1]
		var out bytes.Buffer
		if !printCLIHelp(&out, []string{command, "--help"}) || !strings.Contains(out.String(), entry.example) {
			t.Fatalf("missing command example: %s", command)
		}
	}
	var out bytes.Buffer
	if printCLIHelp(&out, nil) || printCLIHelp(&out, []string{"verify", "config.json", "--execute"}) || printCLIHelp(&out, []string{"unknown", "--help"}) {
		t.Fatal("help intercepted non-help arguments")
	}
}
