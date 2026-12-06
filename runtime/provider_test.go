package main

import (
	"strings"
	"testing"
	"time"
)

func TestProviderArgs(t *testing.T) {
	for _, provider := range []string{"codex", "claude"} {
		request := providerRequest{Provider: provider, Model: "model", Root: ".", Prompt: "-literal", Timeout: time.Minute}
		tool, args, err := providerArgs(request)
		if err != nil || tool != provider || args[len(args)-2] != "--" || args[len(args)-1] != request.Prompt {
			t.Fatalf("unexpected argv: %s %v %v", tool, args, err)
		}
		if strings.Contains(strings.Join(args, " "), "bypass") {
			t.Fatal("permission bypass")
		}
	}
	if _, _, err := providerArgs(providerRequest{Provider: "mock"}); err == nil {
		t.Fatal("invalid request accepted")
	}
}

func TestParseProviderUsage(t *testing.T) {
	for _, tc := range []struct {
		name, provider, data string
		ok                   bool
	}{
		{"codex", "codex", "{\"type\":\"turn.completed\",\"usage\":{\"input_tokens\":10,\"output_tokens\":2}}", true},
		{"failed turn", "codex", "{\"type\":\"turn.failed\"}", false},
		{"missing completion", "codex", "{\"type\":\"thread.started\"}", false},
		{"malformed", "codex", "not json", false},
		{"claude", "claude", "{\"type\":\"result\",\"subtype\":\"success\",\"usage\":{\"input_tokens\":10,\"output_tokens\":2,\"cache_read_input_tokens\":5}}", true},
		{"claude failed", "claude", "{\"type\":\"result\",\"subtype\":\"success\",\"is_error\":true}", false},
		{"negative", "codex", "{\"type\":\"turn.completed\",\"usage\":{\"input_tokens\":-1}}", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			usage, err := parseProviderUsage(tc.provider, []byte(tc.data))
			if (err == nil) != tc.ok {
				t.Fatalf("usage: %+v, error: %v", usage, err)
			}
			if tc.ok && (usage.Input == nil || *usage.Input != 10 || usage.Output == nil || *usage.Output != 2) {
				t.Fatal("incorrect usage")
			}
		})
	}
}

func TestProviderOutputLimit(t *testing.T) {
	var out providerOutput
	p := make([]byte, providerOutputLimit+1)
	n, err := out.Write(p)
	if err != nil || n != len(p) || !out.overflow || out.buffer.Len() > providerOutputLimit {
		t.Fatal("output limit not enforced")
	}
}
