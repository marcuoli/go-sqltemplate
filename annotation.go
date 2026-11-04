package sqltemplate

import (
	"errors"
	"strconv"
	"strings"
)

func annotationPrefix(namespace string) string { return "/* " + namespace + ":" }

// Comment serializes the sole canonical execution marker.
func (r Reference) Comment() (string, error) {
	if err := r.Validate(); err != nil {
		return "", err
	}
	return annotationPrefix(r.namespace) + r.component + ":" + r.String() + " */", nil
}

// Annotate places the marker after the first command (after an existing hint).
// Anonymous block markers start on the line below DECLARE or BEGIN.
// Original bytes are recoverable exactly. Legacy prefixes remain readable but
// are migrated to this placement when adapted again.
func (r Reference) Annotate(statement string) (string, error) {
	prefix := annotationPrefix(r.namespace)
	marker, err := r.Comment()
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(statement) == "" {
		return "", errors.New("SQL annotation requires a statement")
	}
	if existing, body, ok := ParseReference(r.namespace, statement); ok {
		if existing != r || strings.TrimSpace(body) == "" || strings.HasPrefix(strings.TrimSpace(body), prefix) {
			return "", errors.New("conflicting or duplicate SQL annotation")
		}
		statement = body
	}
	if strings.HasPrefix(strings.TrimSpace(statement), prefix) {
		return "", errors.New("malformed SQL annotation")
	}
	position, err := AnnotationPosition(r.namespace, statement)
	if err != nil {
		return "", err
	}
	// Some reviewed catalogs retain a historical component-only marker as
	// original source. It is not a numbered execution identity; preserve it.
	tail := statement[position:]
	if len(tail) > 0 && (tail[0] == ' ' || tail[0] == '\n') {
		tail = tail[1:]
	}
	if strings.HasPrefix(tail, prefix) &&
		!strings.HasPrefix(tail, prefix+r.component+" */") {
		return "", errors.New("conflicting or duplicate SQL annotation")
	}
	return statement[:position] + annotationSeparator(statement, position) + marker + statement[position:], nil
}

// ParseReference recognizes first-command markers and legacy numbered prefixes.
// Markers in strings or later query blocks are not execution identities.
func ParseReference(namespace, statement string) (reference Reference, body string, ok bool) {
	if !annotationToken(namespace) {
		return Reference{}, statement, false
	}
	prefix := annotationPrefix(namespace)
	start, end, legacyPrefix := 0, 0, strings.HasPrefix(statement, prefix)
	if legacyPrefix {
		end = strings.Index(statement, " */\n")
	} else {
		position, err := AnnotationPosition(namespace, statement)
		if err != nil || !(strings.HasPrefix(statement[position:], " "+prefix) ||
			annotationSeparator(statement, position) == "\n" && strings.HasPrefix(statement[position:], "\n"+prefix)) {
			return Reference{}, statement, false
		}
		start = position + 1
		if offset := strings.Index(statement[start:], " */"); offset >= 0 {
			end = start + offset
		} else {
			end = -1
		}
	}
	if end < 0 {
		return Reference{}, statement, false
	}
	component, rest, found := strings.Cut(statement[start+len(prefix):end], ":")
	if !found {
		return Reference{}, statement, false
	}
	commandID, numberText, found := strings.Cut(rest, ":")
	if !found {
		return Reference{}, statement, false
	}
	number, err := strconv.ParseUint(numberText, 10, 32)
	if err != nil || strconv.FormatUint(number, 10) != numberText {
		return Reference{}, statement, false
	}
	ref, err := NewReference(namespace, component, commandID, uint32(number))
	if err != nil {
		return Reference{}, statement, false
	}
	if legacyPrefix {
		return ref, statement[end+4:], true
	}
	return ref, statement[:start-1] + statement[end+3:], true
}

// AnnotationPosition only examines the opening command and its hint;
// it never searches literals or inner queries for a convenient keyword.
// Namespace must use the same validated token contract as NewReference.
// Oracle's nested-statement adapter reuses this same insertion boundary.
func AnnotationPosition(namespace, source string) (int, error) {
	if !annotationToken(namespace) {
		return 0, errors.New("invalid SQL annotation namespace")
	}
	prefix := annotationPrefix(namespace)
	i := 0
	for {
		for i < len(source) && (annotationSpace(source[i]) || source[i] == ';') {
			i++
		}
		if strings.HasPrefix(source[i:], prefix) {
			return 0, errors.New("misplaced SQL annotation prefix")
		}
		if strings.HasPrefix(source[i:], "--") || strings.HasPrefix(source[i:], "#") {
			for i < len(source) && source[i] != '\r' && source[i] != '\n' {
				i++
			}
			continue
		}
		if strings.HasPrefix(source[i:], "/*") {
			end := strings.Index(source[i+2:], "*/")
			if end < 0 {
				return 0, errors.New("unclosed SQL opening comment")
			}
			i += end + 4
			continue
		}
		break
	}
	start := i
	for i < len(source) && (source[i] >= 'a' && source[i] <= 'z' || source[i] >= 'A' && source[i] <= 'Z') {
		i++
	}
	if i == start {
		return 0, errors.New("SQL opening command is unavailable")
	}
	position := i
	for i < len(source) && annotationSpace(source[i]) {
		i++
	}
	if strings.HasPrefix(source[i:], "/*+") {
		end := strings.Index(source[i+3:], "*/")
		if end < 0 {
			return 0, errors.New("unclosed SQL optimizer hint")
		}
		return i + end + 5, nil
	}
	if strings.HasPrefix(source[i:], "--+") {
		for i < len(source) && source[i] != '\r' && source[i] != '\n' {
			i++
		}
		if i == len(source) {
			return 0, errors.New("SQL line hint has no following statement")
		}
		if source[i] == '\r' {
			i++
		}
		if i < len(source) && source[i] == '\n' {
			i++
		}
		return i, nil
	}
	return position, nil
}

func annotationSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\r' || c == '\n' }

func annotationSeparator(source string, position int) string {
	start := position
	for start > 0 && (source[start-1] >= 'a' && source[start-1] <= 'z' || source[start-1] >= 'A' && source[start-1] <= 'Z') {
		start--
	}
	command := source[start:position]
	if strings.EqualFold(command, "DECLARE") || strings.EqualFold(command, "BEGIN") {
		return "\n"
	}
	return " "
}

// Annotation recognizes the legacy unnumbered prefix for source recovery only.
// Numbered execution uses ParseReference and Reference.Annotate.
// not marker-like SQL literals or comments elsewhere. The returned body keeps
// the exact canonical/catalog source bytes separate from executable annotation.
func Annotation(namespace, statement string) (component, commandID, body string, ok bool) {
	if !annotationToken(namespace) {
		return "", "", statement, false
	}
	prefix := annotationPrefix(namespace)
	if !strings.HasPrefix(statement, prefix) {
		return "", "", statement, false
	}
	end := strings.Index(statement, " */\n")
	if end < 0 {
		return "", "", statement, false
	}
	identity := statement[len(prefix):end]
	component, commandID, found := strings.Cut(identity, ":")
	if !found || !annotationToken(component) || !annotationToken(commandID) {
		return "", "", statement, false
	}
	return component, commandID, statement[end+4:], true
}

func annotationToken(value string) bool {
	if len(value) == 0 || len(value) > 256 {
		return false
	}
	for i := range len(value) {
		c := value[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' {
			continue
		}
		if c >= '0' && c <= '9' || i > 0 && (c == '_' || c == '-' || c == '.') {
			continue
		}
		return false
	}
	return true
}
