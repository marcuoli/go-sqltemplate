package sqltemplate

import (
	"errors"
	"fmt"
	"strconv"
)

// Reference identifies one fixed SQL site within a catalog-owned command.
// Its private value fields preserve the identity when copied or shared.
type Reference struct {
	namespace string
	component string
	commandID string
	number    uint32
}

// NewReference constructs an identity from trusted catalog metadata.
// Namespace, component and commandID require 1-256 ASCII bytes: an alphanumeric
// first byte followed by alphanumeric bytes, underscores, periods or hyphens.
// Number must be positive.
func NewReference(namespace, component, commandID string, number uint32) (Reference, error) {
	ref := Reference{namespace: namespace, component: component, commandID: commandID, number: number}
	if err := ref.Validate(); err != nil {
		return Reference{}, err
	}
	return ref, nil
}

// Namespace returns the caller-owned annotation namespace.
func (r Reference) Namespace() string { return r.namespace }

// Component returns the catalog component.
func (r Reference) Component() string { return r.component }

// CommandID returns the catalog command identifier.
func (r Reference) CommandID() string { return r.commandID }

// Number returns the explicitly assigned SQL site number.
func (r Reference) Number() uint32 { return r.number }

// IsZero reports whether every identity field is unset.
func (r Reference) IsZero() bool { return r == Reference{} }

// Validate rejects missing identities and tokens unsafe for execution headers.
func (r Reference) Validate() error {
	if !annotationToken(r.namespace) || !annotationToken(r.component) || !annotationToken(r.commandID) || r.number == 0 {
		return errors.New("invalid SQL execution reference")
	}
	return nil
}

// String returns the searchable command and fixed SQL number, or empty for zero.
// Component remains a separate namespace and is included in execution headers.
func (r Reference) String() string {
	if r.IsZero() {
		return ""
	}
	return r.commandID + ":" + strconv.FormatUint(uint64(r.number), 10)
}

// Site declares a stable role and its explicitly assigned SQL number.
// Retired numbers must not be reused by the owning catalog.
type Site struct {
	Role   string
	Number uint32
}

// Plan holds a defensive copy of one command's fixed site declarations.
// Declaration order never allocates or renumbers sites.
type Plan struct {
	namespace string
	component string
	commandID string
	sites     []Site
}

// NewPlan requires unique roles, unique positive numbers and an outer site.
// Namespace, component, commandID and roles use NewReference's token grammar.
func NewPlan(namespace, component, commandID string, sites []Site) (Plan, error) {
	if _, err := NewReference(namespace, component, commandID, 1); err != nil {
		return Plan{}, err
	}
	roles := make(map[string]bool, len(sites))
	numbers := make(map[uint32]bool, len(sites))
	for _, site := range sites {
		if !annotationToken(site.Role) || site.Number == 0 || roles[site.Role] || numbers[site.Number] {
			return Plan{}, errors.New("invalid or duplicate SQL site declaration")
		}
		roles[site.Role] = true
		numbers[site.Number] = true
	}
	if !roles["outer"] {
		return Plan{}, errors.New("SQL site plan requires an outer role")
	}
	return Plan{namespace: namespace, component: component, commandID: commandID, sites: append([]Site(nil), sites...)}, nil
}

// Reference resolves a declared role without deriving a number at runtime.
func (p Plan) Reference(role string) (Reference, error) {
	for _, site := range p.sites {
		if site.Role == role {
			return NewReference(p.namespace, p.component, p.commandID, site.Number)
		}
	}
	return Reference{}, fmt.Errorf("unknown SQL site role %q", role)
}

// Sites returns a copy in declaration order.
func (p Plan) Sites() []Site { return append([]Site(nil), p.sites...) }
