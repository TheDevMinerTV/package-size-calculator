package main

import "testing"

func TestNoDependencyChanges(t *testing.T) {
	pkg := &packageInfo{Stats: calculatedStats{Size: 47000000, Subdependencies: 378}}
	got, deps := calculateDependencyChanges(pkg, nil, nil)
	if len(deps) != 0 || got.Size != pkg.Stats.Size || got.Subdependencies != pkg.Stats.Subdependencies {
		t.Fatalf("no changes: got %+v and %d changed dependencies, want original measurements", got, len(deps))
	}
}
