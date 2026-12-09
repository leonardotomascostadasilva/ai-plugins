package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCoordinateInvestigationRunsBothReadOnlyAgents(t *testing.T) {
	root := t.TempDir()
	card := filepath.Join(root, "card.md")
	if err := os.WriteFile(card, []byte("CA-01: preserve ordering"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := execute(root, "card", "init", Options{File: card}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	started := make(chan providerRequest, 2)
	release := make(chan struct{})
	completed := make(chan error, 1)
	go func() {
		_, err := coordinate(ctx, root, "card", "investigate", providerRequest{Provider: "claude", Model: "sonnet", Timeout: time.Second},
			func(ctx context.Context, request providerRequest) (providerResult, error) {
				started <- request
				select {
				case <-release:
					return providerResult{Handoff: "Finding"}, nil
				case <-ctx.Done():
					return providerResult{}, ctx.Err()
				}
			})
		completed <- err
	}()
	for i := 0; i < 2; i++ {
		select {
		case request := <-started:
			if !request.ReadOnly {
				t.Fatal("investigator had write access")
			}
		case <-ctx.Done():
			t.Fatal("both agents must start before either can finish")
		}
	}
	close(release)
	if err := <-completed; err != nil {
		t.Fatal(err)
	}
	run, err := location(root, "card")
	if err != nil {
		t.Fatal(err)
	}
	var evidence coordinationEvidence
	if err := readJSON(filepath.Join(run, "agents-investigate.json"), &evidence); err != nil {
		t.Fatal(err)
	}
	if len(evidence.Handoffs) != 2 || evidence.Handoffs[0].Role == evidence.Handoffs[1].Role {
		t.Fatalf("expected two distinct handoffs, got %+v", evidence.Handoffs)
	}
}
