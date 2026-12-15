package svg2image

import "testing"

func TestActiveSVGReferenceDepthCountsAllReferenceKinds(t *testing.T) {
	budget := &temporarySurfaceBudget{
		maskStack:   map[string]bool{"mask-a": true, "mask-b": true},
		filterStack: map[string]bool{"filter-a": true},
	}
	useStack := map[string]bool{"use-a": true, "feImage:b": true}
	clipStack := map[string]bool{"clip-a": true, "clip-b": true, "clip-c": true}

	if got, want := activeSVGReferenceDepth(useStack, clipStack, budget), 8; got != want {
		t.Fatalf("activeSVGReferenceDepth() = %d, want %d", got, want)
	}
}

func TestActiveSVGReferenceDepthHandlesNilAndEmptyStacks(t *testing.T) {
	if got := activeSVGReferenceDepth(nil, nil, nil); got != 0 {
		t.Fatalf("empty activeSVGReferenceDepth() = %d, want 0", got)
	}

	budget := &temporarySurfaceBudget{}
	if got := activeSVGReferenceDepth(map[string]bool{"use": true}, nil, budget); got != 1 {
		t.Fatalf("single-stack activeSVGReferenceDepth() = %d, want 1", got)
	}
}

func TestActiveSVGReferenceDepthCountsNestedMechanismsTowardLimit(t *testing.T) {
	budget := &temporarySurfaceBudget{
		maskStack:   map[string]bool{"mask": true},
		filterStack: map[string]bool{"filter": true},
	}
	useStack := map[string]bool{"use": true, "feImage:fragment": true}
	clipStack := map[string]bool{"clip": true}

	if got := activeSVGReferenceDepth(useStack, clipStack, budget); got != 5 {
		t.Fatalf("combined reference depth = %d, want 5", got)
	}
	if activeSVGReferenceDepth(useStack, clipStack, budget) < maxSVGReferenceDepth {
		t.Fatalf("test setup must represent a depth that contributes toward the %d limit", maxSVGReferenceDepth)
	}
}
