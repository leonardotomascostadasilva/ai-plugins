package main

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestProviderSubprocess(t *testing.T) {
	for _, name := range []string{"codex", "claude"} {
		t.Run(name, func(t *testing.T) {
			installTestProcess(t, name)
			t.Setenv("TEST_PROVIDER_MODE", "success")
			var captured []byte
			result, err := runProvider(context.Background(), providerRequest{Provider: name, Model: "test-model", Root: t.TempDir(), Prompt: "test", Timeout: 5 * time.Second, Capture: func(data []byte) error {
				captured = append([]byte(nil), data...)
				return nil
			}})
			if len(captured) == 0 || hash(captured) != result.Digest {
				t.Fatal("captured output does not match provider digest")
			}
			if err != nil || result.Usage.Input == nil || *result.Usage.Input != 10 || result.Usage.Output == nil || *result.Usage.Output != 5 {
				t.Fatalf("result=%+v error=%v", result, err)
			}
			total, ok := measuredTokens(name, result.Usage)
			want := int64(15)
			if name == "claude" {
				want = 20
			}
			if !ok || total != want || !checksHashPattern.MatchString(result.Digest) {
				t.Fatalf("invalid evidence or usage: %+v", result)
			}
		})
	}
}

func TestProviderSubprocessFailures(t *testing.T) {
	installTestProcess(t, "codex")
	request := providerRequest{Provider: "codex", Model: "test-model", Root: t.TempDir(), Prompt: "test", Timeout: 5 * time.Second}
	for _, tc := range []struct {
		mode, message string
	}{
		{"exit", "provider process failed"},
		{"invalid", "invalid Codex event"},
		{"overflow", "provider output exceeded limit"},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			t.Setenv("TEST_PROVIDER_MODE", tc.mode)
			result, err := runProvider(context.Background(), request)
			if err == nil || !strings.Contains(err.Error(), tc.message) || result.Usage.Input != nil {
				t.Fatalf("result=%+v err=%v", result, err)
			}
		})
	}
	t.Setenv("TEST_PROVIDER_MODE", "slow")
	request.Timeout = 150 * time.Millisecond
	if _, err := runProvider(context.Background(), request); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("timeout: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := runProvider(ctx, request); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation: %v", err)
	}
	t.Setenv("PATH", t.TempDir())
	if _, err := runProvider(context.Background(), request); err == nil {
		t.Fatal("missing executable accepted")
	}
	request.Model = ""
	if _, err := runProvider(context.Background(), request); err == nil {
		t.Fatal("invalid request accepted")
	}
}
