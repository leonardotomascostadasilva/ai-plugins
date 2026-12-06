package main

import (
	"errors"
	"fmt"
)

type evalBudget struct {
	limit       int64
	maxAttempts int
	attempts    int
	total       int64
	known       bool
}

func newEvalBudget(limit int64, attempts int) (*evalBudget, error) {
	if attempts == 0 {
		attempts = 1
	}
	if attempts < 1 || attempts > maxRepairAttempts+1 || limit < 0 || limit > 1_000_000_000_000 || (attempts > 1 && limit == 0) {
		return nil, errors.New("one to three attempts; retries require an explicit positive token budget")
	}
	return &evalBudget{limit: limit, maxAttempts: attempts, known: true}, nil
}

func measuredTokens(provider string, usage providerUsage) (int64, bool) {
	values := []*int64{usage.Input, usage.Output}
	switch provider {
	case "codex":
		// Cached input is already included in Codex input.
	case "claude":
		values = append(values, usage.Cached, usage.CacheCreation)
	default:
		return 0, false
	}
	var total int64
	for _, value := range values {
		if value == nil || *value < 0 || *value > 1_000_000_000_000 {
			return 0, false
		}
		total += *value
	}
	return total, true
}

func (b *evalBudget) begin() error {
	if b.attempts >= b.maxAttempts || (b.limit > 0 && (!b.known || b.total >= b.limit)) {
		return errors.New("evaluation attempt or token budget exhausted")
	}
	b.attempts++
	return nil
}

func (b *evalBudget) observe(provider string, usage providerUsage) error {
	total, known := measuredTokens(provider, usage)
	b.known = b.known && known
	b.total += total
	if b.limit > 0 && !b.known {
		return errors.New("token usage unknown; stop before another invocation")
	}
	if b.limit > 0 && b.total > b.limit {
		return fmt.Errorf("observed token budget exceeded: %d > %d", b.total, b.limit)
	}
	return nil
}

func (b *evalBudget) measured() *int64 {
	if !b.known || b.attempts == 0 {
		return nil
	}
	total := b.total
	return &total
}
