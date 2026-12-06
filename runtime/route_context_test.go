package main

import (
	"path/filepath"
	"testing"
)

func TestRouteEscalation(t *testing.T) {
	plan, err := selectRoute("simple", false, true)
	if err != nil || plan.Risk != "high" || len(plan.Roles) != 6 || !plan.Gate {
		t.Fatalf("bad escalation: %+v %v", plan, err)
	}
	plan, err = selectRoute("simple", true, false)
	if err != nil || len(plan.Roles) != 0 || plan.Gate {
		t.Fatal("read-only route delegated implementation")
	}
	if _, err := selectRoute("unknown", false, false); err == nil {
		t.Fatal("unknown risk accepted")
	}
}

func TestSelectedTaskContext(t *testing.T) {
	root := t.TempDir()
	spec, plan := filepath.Join(root, "spec"), filepath.Join(root, "plan")
	writeFixture(t, spec, "Fix")
	writeFixture(t, plan, `[{"id":"a","scope":"first","criteria":["test"]},{"id":"b","scope":"second","criteria":["build"],"depends_on":["a"]}]`)
	call := func(action string, opts Options) {
		t.Helper()
		if _, err := execute(root, "run", action, opts); err != nil {
			t.Fatal(err)
		}
	}
	call("init", Options{File: spec})
	if _, err := selectedTaskContext(root, "run", "b"); err == nil {
		t.Fatal("unapproved context exposed")
	}
	call("approve", Options{Confirm: true})
	call("plan", Options{File: plan})
	call("claim", Options{})
	call("pass", Options{Task: "a", Evidence: "done"})
	result, err := selectedTaskContext(root, "run", "b")
	if err != nil || result.Task.ID != "b" || len(result.Dependencies) != 1 || result.Dependencies[0].Evidence != "done" {
		t.Fatalf("bad context: %+v %v", result, err)
	}
}
