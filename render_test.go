package sqltemplate

import (
	"strings"
	"testing"
)

type embeddedSlots struct{ Value Fragment }

func TestRenderNamedFragmentsPreservesBindsAndSQLText(t *testing.T) {
	slots := struct{ Value, Predicate Fragment }{"CAST(NULL AS DATE)", "S.SID = :sid"}
	source := "SELECT {{.Value}} AS EXECUTION_START\nFROM GV$SESSION S\nWHERE {{.Predicate}} AND S.PROGRAM LIKE 'client%'"
	got, err := Render("sessions", source, slots)
	if err != nil {
		t.Fatal(err)
	}
	want := "SELECT CAST(NULL AS DATE) AS EXECUTION_START\nFROM GV$SESSION S\nWHERE S.SID = :sid AND S.PROGRAM LIKE 'client%'"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestRenderRejectsInvalidCatalogDefinitions(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		slots        any
	}{
		{"empty-source", "   ", struct{}{}},
		{"promoted", "{{.Value}}", struct{ *embeddedSlots }{}},
		{"missing", "{{.Missing}}", struct{ Value Fragment }{"1"}},
		{"empty", "{{.Value}}", struct{ Value Fragment }{"  "}},
		{"untyped", "{{.Value}}", struct{ Value string }{"1"}},
		{"map", "{{.Value}}", map[string]Fragment{"Value": "1"}},
		{"syntax", "{{.Value", struct{ Value Fragment }{"1"}},
		{"conditional", "{{if .Value}}1{{end}}", struct{ Value Fragment }{"1"}},
		{"function", "{{printf \"%s\" .Value}}", struct{ Value Fragment }{"1"}},
		{"nested", "{{.Value}}", struct{ Value Fragment }{"{{.Other}}"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Render(tc.name, tc.source, tc.slots)
			if err == nil || got != "" {
				t.Fatalf("got %q, %v; want error without partial SQL", got, err)
			}
			if !strings.Contains(err.Error(), tc.name) {
				t.Fatalf("error lacks catalog identity: %v", err)
			}
		})
	}
}

func TestMustRenderRejectsBrokenStaticCatalog(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("broken static catalog was accepted")
		}
	}()
	MustRender("broken", "{{.Missing}}", struct{}{})
}
