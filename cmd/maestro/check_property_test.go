package main

import (
	"fmt"
	"math/rand"
	"reflect"
	"strings"
	"testing"
	"testing/quick"
	"time"
)

// The default tickets.md documents, kept apart from the code's constant so
// that a change to either one fails the round trip.
const documentedTimeout = 300 * time.Second

// checkList generates any list of valid checks, so that properties of the
// parser hold for every input rather than for the examples above.
type checkList []check

// Characters a value may hold: letters, digits, punctuation the parser cares
// about (":", "#", "`", "-") and non-ASCII text.
const valueRunes = "abcXYZ019 :#`-_./'\"=é→"

func word(r *rand.Rand, alphabet string, min, max int) string {
	runes := []rune(alphabet)
	var b strings.Builder
	for range min + r.Intn(max-min+1) {
		b.WriteRune(runes[r.Intn(len(runes))])
	}
	return b.String()
}

// value is non-empty text without surrounding spaces, as the parser keeps it.
func value(r *rand.Rand) string {
	for {
		if v := strings.TrimSpace(word(r, valueRunes, 1, 12)); v != "" {
			return v
		}
	}
}

func (checkList) Generate(r *rand.Rand, size int) reflect.Value {
	n := 1 + r.Intn(4)
	list := make(checkList, 0, n)
	for i := range n {
		c := check{
			ID:      fmt.Sprintf("%s-%d", word(r, "abcz019", 1, 6), i),
			Run:     value(r),
			Exit:    r.Intn(256),
			Timeout: time.Duration(1+r.Intn(3600)) * time.Second,
		}
		// The defaults are common, so render can leave them out.
		if r.Intn(3) == 0 {
			c.Exit = 0
		}
		if r.Intn(3) == 0 {
			c.Timeout = documentedTimeout
		}
		for range r.Intn(3) {
			c.Contains = append(c.Contains, value(r))
		}
		for range r.Intn(3) {
			c.Absent = append(c.Absent, value(r))
		}
		list = append(list, c)
	}
	return reflect.ValueOf(list)
}

// render writes checks in one of several layouts: keys in any order, the
// defaults sometimes left out, comments, extra blank lines, and either a plain
// file or a fenced block with prose around it.
func render(list checkList, r *rand.Rand) string {
	var b strings.Builder
	fenced := r.Intn(2) == 0
	if fenced {
		b.WriteString("# Ticket\n\nSome prose: not a check.\n\n```checks\n")
	}
	for _, c := range list {
		lines := []string{"id: " + c.ID, "run: " + c.Run}
		if c.Exit != 0 || r.Intn(2) == 0 {
			lines = append(lines, fmt.Sprintf("exit: %d", c.Exit))
		}
		if c.Timeout != documentedTimeout || r.Intn(2) == 0 {
			lines = append(lines, fmt.Sprintf("timeout: %d", c.Timeout/time.Second))
		}
		for _, s := range c.Contains {
			lines = append(lines, "contains: "+s)
		}
		for _, s := range c.Absent {
			lines = append(lines, "absent: "+s)
		}
		// Any order, except that repeated keys keep theirs: shuffle every
		// line, then put the contains and absent values back in order.
		r.Shuffle(len(lines), func(i, j int) { lines[i], lines[j] = lines[j], lines[i] })
		next := map[string][]string{"contains": c.Contains, "absent": c.Absent}
		for i, line := range lines {
			key, _, _ := strings.Cut(line, ":")
			if values, ok := next[key]; ok {
				lines[i], next[key] = key+": "+values[0], values[1:]
			}
		}
		if r.Intn(2) == 0 {
			b.WriteString("# a comment\n")
		}
		for _, line := range lines {
			b.WriteString(strings.Repeat(" ", r.Intn(3)) + line + "\n")
		}
		b.WriteString(strings.Repeat("\n", 1+r.Intn(2)))
	}
	if fenced {
		b.WriteString("```\n\nMore prose.\n")
	}
	return b.String()
}

func normalize(list checkList) checkList {
	out := make(checkList, len(list))
	for i, c := range list {
		if len(c.Contains) == 0 {
			c.Contains = nil
		}
		if len(c.Absent) == 0 {
			c.Absent = nil
		}
		out[i] = c
	}
	return out
}

// The seed is fixed, so a failure reproduces and the suite stays
// deterministic, like every verdict maestro gives.
func quickConfig() *quick.Config {
	return &quick.Config{MaxCount: 500, Rand: rand.New(rand.NewSource(1))}
}

func TestPropertyParseRoundTrip(t *testing.T) {
	layout := rand.New(rand.NewSource(2))
	property := func(list checkList) bool {
		first, err := parseChecks(strings.NewReader(render(list, layout)))
		if err != nil {
			t.Logf("%v", err)
			return false
		}
		second, err := parseChecks(strings.NewReader(render(list, layout)))
		return err == nil && reflect.DeepEqual(normalize(first), normalize(list)) &&
			fingerprint(first) == fingerprint(second)
	}
	if err := quick.Check(property, quickConfig()); err != nil {
		t.Fatal(err)
	}
}

// Two lists that differ in any demand, including text moved across the
// boundary between two fields, never share a fingerprint.
func TestPropertyFingerprintSeesEveryDemand(t *testing.T) {
	property := func(list checkList, at, kind uint8) bool {
		i := int(at) % len(list)
		before := list[i]
		before.Contains = append([]string(nil), before.Contains...)
		before.Absent = append([]string(nil), before.Absent...)
		after := before
		after.Contains = append([]string(nil), before.Contains...)
		after.Absent = append([]string(nil), before.Absent...)
		switch kind % 9 {
		case 0:
			after.Exit = (before.Exit + 1) % 256
		case 1:
			after.Run += "x"
		case 2:
			after.Contains = append(after.Contains, "x")
		case 3:
			after.Timeout += time.Second
		case 4:
			after.ID += "x"
		case 5:
			// The same text demanded as absent instead of present.
			before.Contains = append(before.Contains, "x")
			after.Absent = append(after.Absent, "x")
		case 6:
			// One value that reads like two, against the two values.
			before.Contains = append(before.Contains, "xcontainsy")
			after.Contains = append(after.Contains, "x", "y")
		case 7:
			before.Absent = append(before.Absent, "xabsenty")
			after.Absent = append(after.Absent, "x", "y")
		case 8:
			// Text that reads like a key, moved from the run to the id.
			before.Run = "run" + before.Run
			after.ID += "run"
		}
		one := append(checkList(nil), list...)
		two := append(checkList(nil), list...)
		one[i], two[i] = before, after
		return fingerprint(one) != fingerprint(two)
	}
	if err := quick.Check(property, quickConfig()); err != nil {
		t.Fatal(err)
	}
}
