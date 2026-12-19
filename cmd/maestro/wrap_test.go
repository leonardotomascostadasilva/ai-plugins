package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestWrap(t *testing.T) {
	for _, c := range []struct {
		name, payload, want string
	}{
		{"test command", `{"tool_name":"Bash","tool_input":{"command":"go test ./...","description":"Run tests","timeout":600000}}`, "maestro run -- go test ./..."},
		{"quoted arguments", `{"tool_name":"Bash","tool_input":{"command":"  pytest -k 'a or b' "}}`, "maestro run -- pytest -k 'a or b'"},
		{"bare runner", `{"tool_name":"Bash","tool_input":{"command":"make"}}`, "maestro run -- make"},
		{"substitution", `{"tool_name":"Bash","tool_input":{"command":"go test $(go list ./... | grep -v vendor)"}}`, ""},
		{"expansion", `{"tool_name":"Bash","tool_input":{"command":"go test $PKG ./cmd/*"}}`, "maestro run -- go test $PKG ./cmd/*"},
		{"env prefix", `{"tool_name":"Bash","tool_input":{"command":"CGO_ENABLED=0 go build ./..."}}`, ""},
		{"watch", `{"tool_name":"Bash","tool_input":{"command":"npm test -- --watch"}}`, ""},
		{"debugger", `{"tool_name":"Bash","tool_input":{"command":"pytest --pdb"}}`, ""},
		{"pipe", `{"tool_name":"Bash","tool_input":{"command":"go test ./... | tail"}}`, ""},
		{"redirect", `{"tool_name":"Bash","tool_input":{"command":"go test ./... 2>&1"}}`, ""},
		{"command list", `{"tool_name":"Bash","tool_input":{"command":"cd app && npm test"}}`, ""},
		{"already wrapped", `{"tool_name":"Bash","tool_input":{"command":"maestro run -- go test ./..."}}`, ""},
		{"prefix only", `{"tool_name":"Bash","tool_input":{"command":"gotest"}}`, ""},
		{"other command", `{"tool_name":"Bash","tool_input":{"command":"git status"}}`, ""},
		{"background", `{"tool_name":"Bash","tool_input":{"command":"go test ./...","run_in_background":true}}`, ""},
		{"other tool", `{"tool_name":"Read","tool_input":{"command":"go test ./..."}}`, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			var out bytes.Buffer
			if err := wrap(strings.NewReader(c.payload), &out); err != nil {
				t.Fatal(err)
			}
			if c.want == "" {
				if out.Len() != 0 {
					t.Fatalf("want no output, got %s", out.String())
				}
				return
			}
			var got struct {
				Specific struct {
					Event string         `json:"hookEventName"`
					Input map[string]any `json:"updatedInput"`
				} `json:"hookSpecificOutput"`
			}
			if err := json.Unmarshal(out.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if got.Specific.Event != "PreToolUse" || got.Specific.Input["command"] != c.want {
				t.Fatalf("got %s", out.String())
			}
			var sent map[string]any
			_ = json.Unmarshal([]byte(c.payload), &sent)
			for key, value := range sent["tool_input"].(map[string]any) {
				if key != "command" && got.Specific.Input[key] != value {
					t.Fatalf("field %s not kept: %s", key, out.String())
				}
			}
		})
	}
	if err := wrap(strings.NewReader("not json"), &bytes.Buffer{}); err == nil {
		t.Fatal("want an error for a malformed payload")
	}
}
