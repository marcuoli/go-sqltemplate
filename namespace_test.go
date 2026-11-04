package sqltemplate

import "testing"

func TestNamespaceValidationAndIsolation(t *testing.T) {
	for _, namespace := range []string{"", "bad namespace", "close*/", "line\nbreak", "é", string(make([]byte, 257))} {
		if _, err := NewReference(namespace, "catalog", "query", 1); err == nil {
			t.Errorf("accepted namespace %q", namespace)
		}
		if _, err := AnnotationPosition(namespace, "SELECT 1"); err == nil {
			t.Errorf("accepted insertion namespace %q", namespace)
		}
		if _, body, ok := ParseReference(namespace, "SELECT 1"); ok || body != "SELECT 1" {
			t.Errorf("invalid namespace changed the source")
		}
	}
	first, err := NewReference("first", "catalog", "query", 1)
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewReference("second", "catalog", "query", 1)
	if err != nil {
		t.Fatal(err)
	}
	if first == second || first.String() != second.String() || first.Namespace() != "first" {
		t.Fatal("namespace identity is not isolated")
	}
	statement, err := first.Annotate("SELECT /*+ FULL(T) */ 1 AS N FROM T")
	if err != nil {
		t.Fatal(err)
	}
	if _, body, ok := ParseReference("second", statement); ok || body != statement {
		t.Fatal("foreign namespace was consumed")
	}
	parsed, body, ok := ParseReference("first", statement)
	if !ok || parsed != first || body != "SELECT /*+ FULL(T) */ 1 AS N FROM T" {
		t.Fatal("own annotation failed to round trip")
	}
	plan, err := NewPlan("second", "catalog", "query", []Site{{Role: "outer", Number: 7}})
	if err != nil {
		t.Fatal(err)
	}
	planned, err := plan.Reference("outer")
	if err != nil || planned.Namespace() != "second" || planned.Number() != 7 {
		t.Fatal("plan lost namespace or fixed numbering")
	}
}
