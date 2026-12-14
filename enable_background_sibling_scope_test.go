package svg2image

import "testing"

func TestSiblingBackgroundScopesAreIsolatedAndOrderIndependent(t *testing.T) {
	rootValue := enableBackground{mode: enableBackgroundAccumulate, regionValid: true}
	root := &backgroundContext{mode: rootValue.mode, value: rootValue}
	budget := &temporarySurfaceBudget{background: root}

	firstValue := enableBackground{
		mode: enableBackgroundNew,
		region: enableBackgroundRegion{x: 1, y: 2, width: 10, height: 11},
		hasRegion: true,
		regionValid: true,
	}
	restoreFirst := budget.pushBackgroundScope(firstValue)
	first := budget.background
	if first.parent != root || !first.available {
		t.Fatalf("first sibling scope = %#v, want independent active scope under root", first)
	}
	restoreFirst()
	if budget.background != root {
		t.Fatal("first sibling did not restore root before next sibling")
	}

	secondValue := enableBackground{
		mode: enableBackgroundNew,
		region: enableBackgroundRegion{x: 20, y: 30, width: 40, height: 50},
		hasRegion: true,
		regionValid: true,
	}
	restoreSecond := budget.pushBackgroundScope(secondValue)
	second := budget.background
	if second.parent != root {
		t.Fatalf("second sibling parent = %p, want root %p; sibling scope leaked", second.parent, root)
	}
	if second == first || second.region == first.region {
		t.Fatalf("second sibling reused first sibling scope/region: first=%#v second=%#v", first, second)
	}
	restoreSecond()
	if budget.background != root {
		t.Fatal("second sibling did not restore root")
	}
}
