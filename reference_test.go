package sqltemplate

import (
	"reflect"
	"strings"
	"testing"
)

func TestReferenceRejectsUnsafeOrZeroIdentity(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, component, commandID string
		number                     uint32
	}{
		{"empty component", "", "java", 2},
		{"empty command", "o2o", "", 2},
		{"zero number", "o2o", "java", 0},
		{"component injection", "o2o */", "java", 2},
		{"command injection", "o2o", "java:2", 2},
		{"whitespace", "o2o", "two words", 2},
		{"newline", "o2o", "java\nsecret", 2},
		{"non ascii", "o2o", "ação", 2},
		{"long component", strings.Repeat("a", 257), "java", 2},
		{"long command", "o2o", strings.Repeat("a", 257), 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ref, err := NewReference("sample", tc.component, tc.commandID, tc.number)
			if err == nil || !ref.IsZero() {
				t.Fatalf("accepted invalid identity: %v, %v", ref, err)
			}
		})
	}
	var zero Reference
	if !zero.IsZero() || zero.String() != "" || zero.Validate() == nil {
		t.Fatal("zero reference must be empty and invalid")
	}
	if got, err := zero.Annotate("SELECT 1"); err == nil || got != "" {
		t.Fatalf("zero reference annotated SQL: %q, %v", got, err)
	}
}

func TestPlanPreservesExplicitNumbers(t *testing.T) {
	t.Parallel()
	sites := []Site{{Role: "fetch", Number: 8}, {Role: "outer", Number: 1}, {Role: "open", Number: 4}}
	want := []Site{{Role: "fetch", Number: 8}, {Role: "outer", Number: 1}, {Role: "open", Number: 4}}
	plan, err := NewPlan("sample", "o2o", "java", sites)
	if err != nil {
		t.Fatal(err)
	}
	sites[0] = Site{Role: "changed", Number: 99}
	gotSites := plan.Sites()
	if !reflect.DeepEqual(gotSites, want) {
		t.Fatalf("site declarations changed: %#v", gotSites)
	}
	gotSites[1] = Site{Role: "changed", Number: 99}
	if !reflect.DeepEqual(plan.Sites(), want) {
		t.Fatal("Sites exposes mutable declarations")
	}
	for _, site := range want {
		ref, err := plan.Reference(site.Role)
		if err != nil || ref.Number() != site.Number || ref.CommandID() != "java" || ref.Component() != "o2o" {
			t.Fatalf("role %q lost its explicit identity: %#v, %v", site.Role, ref, err)
		}
	}
	reordered, err := NewPlan("sample", "o2o", "java", []Site{want[2], want[0], want[1]})
	if err != nil {
		t.Fatal(err)
	}
	for _, site := range want {
		a, _ := plan.Reference(site.Role)
		b, _ := reordered.Reference(site.Role)
		if a != b {
			t.Fatalf("declaration order renumbered %q", site.Role)
		}
	}
	if ref, err := plan.Reference("unknown"); err == nil || !ref.IsZero() {
		t.Fatal("unknown role accepted")
	}
	var zero Plan
	if ref, err := zero.Reference("outer"); err == nil || !ref.IsZero() {
		t.Fatal("zero plan accepted")
	}
	for _, tc := range []struct {
		name, component, commandID string
		sites                      []Site
	}{
		{"empty", "o2o", "java", nil},
		{"missing outer", "o2o", "java", []Site{{Role: "open", Number: 1}}},
		{"zero number", "o2o", "java", []Site{{Role: "outer", Number: 0}}},
		{"duplicate role", "o2o", "java", []Site{{Role: "outer", Number: 1}, {Role: "outer", Number: 2}}},
		{"duplicate number", "o2o", "java", []Site{{Role: "outer", Number: 1}, {Role: "open", Number: 1}}},
		{"empty role", "o2o", "java", []Site{{Role: "outer", Number: 1}, {Number: 2}}},
		{"unsafe role", "o2o", "java", []Site{{Role: "outer", Number: 1}, {Role: "two words", Number: 2}}},
		{"unsafe component", "o2o */", "java", []Site{{Role: "outer", Number: 1}}},
		{"unsafe command", "o2o", "java:1", []Site{{Role: "outer", Number: 1}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			plan, err := NewPlan("sample", tc.component, tc.commandID, tc.sites)
			if err == nil || len(plan.Sites()) != 0 {
				t.Fatalf("invalid plan accepted: %#v, %v", plan, err)
			}
		})
	}
}

func TestReferenceNamespaces(t *testing.T) {
	t.Parallel()
	dua, err := NewReference("sample", "dua", "java", 2)
	if err != nil {
		t.Fatal(err)
	}
	o2o, err := NewReference("sample", "o2o", "java", 2)
	if err != nil {
		t.Fatal(err)
	}
	if dua == o2o || dua.String() != "java:2" || o2o.String() != "java:2" {
		t.Fatal("component namespace lost")
	}
	if dua.IsZero() || dua.Validate() != nil || o2o.Validate() != nil {
		t.Fatal("valid references rejected")
	}
	statement, err := dua.Annotate("SELECT 1")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := o2o.Annotate(statement); err == nil || got != "" {
		t.Fatal("namespace conflict accepted")
	}
	max, err := NewReference("sample", "direct", "a-b_c.d", ^uint32(0))
	if err != nil || max.String() != "a-b_c.d:4294967295" {
		t.Fatalf("maximum uint32 identity lost: %v, %v", max, err)
	}
	statement, err = max.Annotate("SELECT 1")
	if err != nil {
		t.Fatal(err)
	}
	parsed, _, ok := ParseReference("sample", statement)
	if !ok || parsed != max {
		t.Fatal("maximum number does not round trip")
	}
}
