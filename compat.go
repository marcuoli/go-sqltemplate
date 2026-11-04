// Package sqltemplate preserves the released root import through compatibility aliases.
// New integrations use the render and reference packages beneath this module.
package sqltemplate

import (
	"github.com/marcuoli/go-sqltemplate/reference"
	"github.com/marcuoli/go-sqltemplate/render"
)

// Fragment retains the reviewed-fragment marker type.
type Fragment = render.Fragment

// Reference retains immutable namespaced execution identity.
type Reference = reference.Reference

// Site retains explicit site-role declarations.
type Site = reference.Site

// Plan retains immutable explicit site numbering.
type Plan = reference.Plan

// Render delegates reviewed fragment substitution.
func Render(name, source string, slots any) (string, error) {
	return render.Render(name, source, slots)
}

// MustRender delegates static catalog construction.
func MustRender(name, source string, slots any) string { return render.MustRender(name, source, slots) }

// NewReference delegates validated execution-identity construction.
func NewReference(namespace, component, commandID string, number uint32) (Reference, error) {
	return reference.NewReference(namespace, component, commandID, number)
}

// NewPlan delegates explicit site-plan construction.
func NewPlan(namespace, component, commandID string, sites []Site) (Plan, error) {
	return reference.NewPlan(namespace, component, commandID, sites)
}

// ParseReference delegates namespace-specific execution marker recovery.
func ParseReference(namespace, statement string) (Reference, string, bool) {
	return reference.ParseReference(namespace, statement)
}

// AnnotationPosition delegates opening-command/hint boundary selection.
func AnnotationPosition(namespace, source string) (int, error) {
	return reference.AnnotationPosition(namespace, source)
}

// Annotation delegates legacy unnumbered-prefix recovery.
func Annotation(namespace, statement string) (string, string, string, bool) {
	return reference.Annotation(namespace, statement)
}
