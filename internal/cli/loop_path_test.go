package cli

import "testing"

func TestCrossPathHelpersPOSIX(t *testing.T) {
	if !isPOSIXAbs("/demo/app") || isPOSIXAbs("demo/app") || isPOSIXAbs(`C:\demo\app`) {
		t.Fatal("unexpected isPOSIXAbs result")
	}
	if !isCrossCleanAbs("/demo/app") || isCrossCleanAbs("/demo/app/") || isCrossCleanAbs("/demo/../app") {
		t.Fatal("unexpected isCrossCleanAbs result")
	}
	if !isCrossRoot("/") || isCrossRoot("/demo") {
		t.Fatal("unexpected isCrossRoot result")
	}
	if got := crossJoin("/demo", "parse.go"); got != "/demo/parse.go" {
		t.Fatalf("crossJoin = %q, want /demo/parse.go", got)
	}
	if got := crossDir("/demo/parse.go"); got != "/demo" {
		t.Fatalf("crossDir = %q, want /demo", got)
	}
	if got := crossBase("/demo/parse.go"); got != "parse.go" {
		t.Fatalf("crossBase = %q, want parse.go", got)
	}
	if rel, ok := crossRelWithin("/demo", "/demo/pkg/parse.go"); !ok || rel != "pkg/parse.go" {
		t.Fatalf("crossRelWithin inside = (%q, %v)", rel, ok)
	}
	if rel, ok := crossRelWithin("/demo", "/demo"); !ok || rel != "." {
		t.Fatalf("crossRelWithin equal = (%q, %v)", rel, ok)
	}
	if _, ok := crossRelWithin("/demo", "/demo-other/parse.go"); ok {
		t.Fatal("crossRelWithin matched sibling prefix")
	}
	if rel, ok := crossRelWithin("/demo", "/demo/foo..bar.go"); !ok || rel != "foo..bar.go" {
		t.Fatalf("crossRelWithin double-dot filename = (%q, %v)", rel, ok)
	}
}
