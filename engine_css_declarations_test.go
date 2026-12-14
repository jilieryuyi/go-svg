package svg2image

import "testing"

func TestCSSDeclarationsIgnoreCommentsWithoutSplittingQuotedContent(t *testing.T) {
	got := cssDeclarations(`fill:red; /* semicolon ; and colon : are comment text */ stroke:blue; transform:translate(1px, 0px) ! /* priority comment ; */ important; content:"/* keep ; this */"`)
	if got["fill"] != "red" {
		t.Fatalf("fill = %q, want red", got["fill"])
	}
	if got["stroke"] != "blue" {
		t.Fatalf("stroke = %q, want blue", got["stroke"])
	}
	if got["transform"] != "translate(1px, 0px)" {
		t.Fatalf("transform = %q, want translate(1px, 0px)", got["transform"])
	}
	if got["content"] != `"/* keep ; this */"` {
		t.Fatalf("content = %q, want quoted comment text preserved", got["content"])
	}
}

func TestCSSDeclarationsRespectNestedAndQuotedSeparators(t *testing.T) {
	got := cssDeclarations(`filter:url("data:image/svg+xml;a:b"); content:"left;middle:right"; transform:translate(calc(1px + 2px), 0px)`)
	if got["filter"] != `url("data:image/svg+xml;a:b")` {
		t.Fatalf("filter = %q, want URL value preserved", got["filter"])
	}
	if got["content"] != `"left;middle:right"` {
		t.Fatalf("content = %q, want quoted separators preserved", got["content"])
	}
	if got["transform"] != "translate(calc(1px + 2px), 0px)" {
		t.Fatalf("transform = %q, want nested function value preserved", got["transform"])
	}
}
