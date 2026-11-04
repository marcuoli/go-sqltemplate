// Package sqltemplate renders catalog-owned SQL from reviewed named fragments.
// It is not a query builder: values belong in binds, and catalogs own all SQL.
package sqltemplate

import (
	"bytes"
	"fmt"
	"reflect"
	"strings"
	"text/template"
	"text/template/parse"
)

// Fragment marks reviewed SQL structure. Never convert user input or bind
// values into a Fragment. Select fragments inside the owning SQL catalog.
type Fragment string

// Render accepts a struct of named Fragment fields. Only direct field actions
// are allowed, so version decisions remain visible in catalog selectors rather
// than hidden in a second programming language inside SQL. Unused fields are
// allowed, enabling related statements to share one capability selection.
func Render(name, source string, slots any) (string, error) {
	fail := func(detail string) (string, error) {
		return "", fmt.Errorf("SQL template %q: %s", name, detail)
	}
	if strings.TrimSpace(source) == "" {
		return fail("SQL source is empty")
	}
	values := reflect.ValueOf(slots)
	if !values.IsValid() || values.Kind() != reflect.Struct {
		return fail("fragments must be a struct")
	}
	tmpl, err := template.New(name).Option("missingkey=error").Parse(source)
	if err != nil {
		return fail(err.Error())
	}
	if len(tmpl.Templates()) != 1 || tmpl.Tree == nil || tmpl.Tree.Root == nil {
		return fail("only one SQL template is permitted")
	}
	for _, node := range tmpl.Tree.Root.Nodes {
		if _, ok := node.(*parse.TextNode); ok {
			continue
		}
		action, ok := node.(*parse.ActionNode)
		if !ok || len(action.Pipe.Decl) != 0 || len(action.Pipe.Cmds) != 1 || len(action.Pipe.Cmds[0].Args) != 1 {
			return fail("only named fragment substitutions are permitted")
		}
		field, ok := action.Pipe.Cmds[0].Args[0].(*parse.FieldNode)
		if !ok || len(field.Ident) != 1 {
			return fail("each substitution must name one fragment field")
		}
		definition, exists := values.Type().FieldByName(field.Ident[0])
		if !exists || len(definition.Index) != 1 {
			return fail("missing direct fragment " + field.Ident[0])
		}
		value := values.Field(definition.Index[0])
		if !value.IsValid() || !value.CanInterface() {
			return fail("missing fragment " + field.Ident[0])
		}
		fragment, ok := value.Interface().(Fragment)
		if !ok || strings.TrimSpace(string(fragment)) == "" {
			return fail("fragment " + field.Ident[0] + " must be a nonempty Fragment")
		}
		if strings.Contains(string(fragment), "{{") || strings.Contains(string(fragment), "}}") {
			return fail("fragment " + field.Ident[0] + " contains unresolved template syntax")
		}
	}
	var output bytes.Buffer
	if err := tmpl.Execute(&output, slots); err != nil {
		return fail(err.Error())
	}
	return output.String(), nil
}

// MustRender is only for static catalog declarations whose invalid definitions
// are programming errors. Use Render on selection paths that return errors.
func MustRender(name, source string, slots any) string {
	statement, err := Render(name, source, slots)
	if err != nil {
		panic(err)
	}
	return statement
}
