# go-sqltemplate

Reviewed SQL fragment substitution, immutable command references and caller-namespaced execution annotations for Go.

```sh
go get github.com/marcuoli/go-sqltemplate@v0.1.2
```

The published module and release builds require Go 1.27.5. Unchanged source passed Windows tests, vet, and build with Go 1.22.0 and an isolated manifest. Integer range requires Go 1.22. The Go 1.21.13 compatibility probe failed.

Functional packages: render and reference. License: [UPL 1.0](LICENSE).

Render accepts a struct whose substituted fields are nonempty Fragment values. Templates permit direct named field substitutions; control flow and nested template logic are rejected. Fragments are trusted, reviewed SQL structure. Bind runtime values through the database driver. This package neither parses arbitrary SQL nor proves that a statement is safe or read-only.

NewReference(namespace, component, commandID, number) creates a validated immutable reference. Its Comment and Annotate methods retain the caller namespace. NewPlan requires explicit unique role/site numbers and an outer role; declaration order never assigns numbers. String returns commandID:number, while Namespace and Component remain separate identity fields.

ParseReference, AnnotationPosition and legacy Annotation receive the namespace explicitly. Annotations preserve optimizer hints and recover the original statement bytes. Only the opening command is examined; marker-like literals and nested statements do not become execution identities. Anonymous blocks place their marker below BEGIN or DECLARE. A parser for one namespace does not consume a different namespace's marker.

The zero Reference cannot be serialized or annotated. References and constructed plans can be shared for concurrent read-only use; Sites returns a copy. The package executes no database operations and stores no credentials.

See the runnable [generic example](examples/query/main.go), [comment conventions](CONTRIBUTING.md), [change workflow](docs/code-management.md) and [public-copy setup](docs/mirroring.md).
## Directory layout

Implementation and focused tests live in render, reference responsibility directories. Runnable consumers live in examples/<purpose>. Existing root imports remain available as thin compatibility aliases for the published v0.1.0 API. New code imports the functional packages.

Functional imports: github.com/marcuoli/go-sqltemplate/render and /reference. Run go run ./examples/query.
