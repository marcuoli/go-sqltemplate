package sqltemplate

import (
	"strings"
	"testing"
)

func TestReferenceAnnotationUsesFirstCommandForEverySQLKind(t *testing.T) {
	ref, err := NewReference("sample", "direct", "fixture", 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, source, want string }{
		{"select", "SELECT 1 AS N", "SELECT /* sample:direct:fixture:1 */ 1 AS N"},
		{"with", "WITH X AS (SELECT 1 AS N) SELECT N AS N FROM X", "WITH /* sample:direct:fixture:1 */ X AS (SELECT 1 AS N) SELECT N AS N FROM X"},
		{"declare", "DECLARE N NUMBER; BEGIN NULL; END;", "DECLARE\n/* sample:direct:fixture:1 */ N NUMBER; BEGIN NULL; END;"},
		{"begin", "BEGIN NULL; END;", "BEGIN\n/* sample:direct:fixture:1 */ NULL; END;"},
		{"declare with leading comment", "-- source\nDECLARE\n N NUMBER; BEGIN NULL; END;", "-- source\nDECLARE\n/* sample:direct:fixture:1 */\n N NUMBER; BEGIN NULL; END;"},
		{"transaction", "SET TRANSACTION READ ONLY", "SET /* sample:direct:fixture:1 */ TRANSACTION READ ONLY"},
		{"mysql", "SHOW VARIABLES", "SHOW /* sample:direct:fixture:1 */ VARIABLES"},
		{"sqlserver", ";WITH X AS (SELECT 1 AS N) SELECT N AS N FROM X", ";WITH /* sample:direct:fixture:1 */ X AS (SELECT 1 AS N) SELECT N AS N FROM X"},
		{"hint", "SELECT /*+ FULL(T) */ T.N AS N FROM T", "SELECT /*+ FULL(T) */ /* sample:direct:fixture:1 */ T.N AS N FROM T"},
		{"line hint", "SELECT --+ FULL(T)\r\n T.N AS N FROM T", "SELECT --+ FULL(T)\r\n /* sample:direct:fixture:1 */ T.N AS N FROM T"},
		{"leading comment", "-- source\r\n/* original */\r\nSELECT 1 AS N", "-- source\r\n/* original */\r\nSELECT /* sample:direct:fixture:1 */ 1 AS N"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ref.Annotate(tc.source)
			if err != nil || got != tc.want {
				t.Fatalf("tagged = %q, %v; want %q", got, err, tc.want)
			}
			parsed, body, ok := ParseReference("sample", got)
			if !ok || parsed != ref || body != tc.source {
				t.Fatalf("reference/source recovery = %v, %q, %v", parsed, body, ok)
			}
			again, err := ref.Annotate(got)
			if err != nil || again != got {
				t.Fatalf("not idempotent: %q, %v", again, err)
			}
		})
	}
}

func TestAnnotatePreservesSQLAndHints(t *testing.T) {
	for _, tc := range []struct{ name, statement, prefix string }{
		{"select", "SELECT 1 AS value FROM DUAL", "SELECT"},
		{"hint", "SELECT /*+ FULL(t) */ t.id AS id FROM tab t WHERE t.id=:id", "SELECT /*+ FULL(t) */"},
		{"cte", "WITH x AS (SELECT 1 AS n FROM DUAL) SELECT n AS n FROM x", "WITH"},
		{"block", "DECLARE n NUMBER; BEGIN SELECT 1 INTO n FROM DUAL; END;", "DECLARE"},
		{"transaction", "SET TRANSACTION READ ONLY", "SET"},
		{"literal", "SELECT '/* sample:other:command */' AS text FROM DUAL", "SELECT"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ref, err := NewReference("sample", "direct", "database_identity", 1)
			if err != nil {
				t.Fatal(err)
			}
			got, err := ref.Annotate(tc.statement)
			if err != nil {
				t.Fatal(err)
			}
			want := tc.prefix + " /* sample:direct:database_identity:1 */" + strings.TrimPrefix(tc.statement, tc.prefix)
			if tc.prefix == "DECLARE" {
				want = "DECLARE\n/* sample:direct:database_identity:1 */" + strings.TrimPrefix(tc.statement, tc.prefix)
			}
			if got != want {
				t.Fatalf("tagged SQL=%q want %q", got, want)
			}
			again, err := ref.Annotate(got)
			if err != nil || again != got {
				t.Fatalf("annotation is not idempotent: %q, %v", again, err)
			}
			parsed, body, ok := ParseReference("sample", got)
			if !ok || parsed != ref || body != tc.statement {
				t.Fatal("tag/body correlation lost")
			}
		})
	}
}

func TestAnnotateRejectsUnsafeOrConflictingIdentity(t *testing.T) {
	for _, tc := range []struct{ name, component, id, statement string }{
		{"empty component", "", "id", "SELECT 1"},
		{"empty id", "direct", "", "SELECT 1"},
		{"whitespace", "direct", "two words", "SELECT 1"},
		{"comment injection", "direct", "id */ SELECT secret /*", "SELECT 1"},
		{"line injection", "direct", "id\nsecret", "SELECT 1"},
		{"non ascii", "direct", "ação", "SELECT 1"},
		{"empty SQL", "direct", "id", "  "},
		{"conflicting", "direct", "id", "/* sample:direct:other */\nSELECT 1"},
		{"malformed", "direct", "id", "/* sample:direct */\nSELECT 1"},
		{"duplicate", "direct", "id", "/* sample:direct:id */\n/* sample:direct:id */\nSELECT 1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ref, err := NewReference("sample", tc.component, tc.id, 1)
			if err != nil {
				return
			}
			if got, err := ref.Annotate(tc.statement); err == nil || got != "" {
				t.Fatalf("accepted unsafe/conflicting tag: %q, %v", got, err)
			}
		})
	}
	if _, err := NewReference("sample", "direct", strings.Repeat("a", 257), 1); err == nil {
		t.Fatal("unbounded identity accepted")
	}
}

func TestAnnotationDoesNotRecognizeDataOrLegacyMarker(t *testing.T) {
	for _, tc := range []struct{ name, sql string }{
		{"literal", "SELECT '/* sample:direct:id */' AS text FROM DUAL"},
		{"legacy", "SELECT /* sample:sql-diagnostics */ 1 AS n FROM DUAL"},
		{"comment elsewhere", "-- comment\n/* sample:direct:id */\nSELECT 1"},
		{"malformed", "/* sample:direct:id */ SELECT 1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, _, ok := Annotation("sample", tc.sql); ok {
				t.Fatal("noncanonical marker recognized")
			}
		})
	}
}

func TestReferenceAnnotationContract(t *testing.T) {
	t.Parallel()
	ref, err := NewReference("sample", "o2o", "java", 2)
	if err != nil {
		t.Fatal(err)
	}
	if ref.String() != "java:2" {
		t.Fatalf("reference=%q", ref.String())
	}
	for _, tc := range []struct{ name, statement, prefix string }{
		{"select", "SELECT 1 AS value FROM DUAL", "SELECT"},
		{"hint and bind", "SELECT /*+ FULL(t) */ t.id AS id FROM tab t WHERE t.id=:id", "SELECT /*+ FULL(t) */"},
		{"quotes and CRLF", "\r\nSELECT '/* sample:o2o:java:2 */', q'[a:b]' AS value\r\nFROM DUAL\r\n", "\r\nSELECT"},
		{"block", "DECLARE n NUMBER; BEGIN SELECT 1 INTO n FROM DUAL; END;", "DECLARE"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tagged, err := ref.Annotate(tc.statement)
			want := tc.prefix + " /* sample:o2o:java:2 */" + strings.TrimPrefix(tc.statement, tc.prefix)
			if tc.prefix == "DECLARE" {
				want = "DECLARE\n/* sample:o2o:java:2 */" + strings.TrimPrefix(tc.statement, tc.prefix)
			}
			if err != nil || tagged != want {
				t.Fatalf("tagged=%q, %v; want %q", tagged, err, want)
			}
			again, err := ref.Annotate(tagged)
			if err != nil || again != tagged {
				t.Fatalf("not idempotent: %q, %v", again, err)
			}
			parsed, body, ok := ParseReference("sample", tagged)
			if !ok || parsed != ref || body != tc.statement {
				t.Fatalf("reference/body lost: %v, %q, %v", parsed, body, ok)
			}
		})
	}
	for _, tc := range []struct{ name, statement string }{
		{"empty", ""},
		{"blank", " \r\n\t"},
		{"other command", "/* sample:o2o:other:2 */\nSELECT 1"},
		{"other number", "/* sample:o2o:java:3 */\nSELECT 1"},
		{"unnumbered", "/* sample:o2o:java */\nSELECT 1"},
		{"duplicate", "/* sample:o2o:java:2 */\n/* sample:o2o:java:2 */\nSELECT 1"},
		{"duplicate after whitespace", "/* sample:o2o:java:2 */\n \r\n/* sample:o2o:java:2 */\nSELECT 1"},
		{"empty tagged body", "/* sample:o2o:java:2 */\n "},
		{"malformed", "/* sample:o2o:java:2 */ SELECT 1"},
		{"prefixed whitespace", " /* sample:o2o:java:2 */\nSELECT 1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := ref.Annotate(tc.statement); err == nil || got != "" {
				t.Fatalf("unsafe statement accepted: %q, %v", got, err)
			}
		})
	}
}

func TestReferenceParserRejectsNoncanonicalHeaders(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, statement string }{
		{"zero", "/* sample:o2o:java:0 */\nSELECT 1"},
		{"negative", "/* sample:o2o:java:-1 */\nSELECT 1"},
		{"plus", "/* sample:o2o:java:+1 */\nSELECT 1"},
		{"leading zero", "/* sample:o2o:java:02 */\nSELECT 1"},
		{"overflow", "/* sample:o2o:java:4294967296 */\nSELECT 1"},
		{"missing number", "/* sample:o2o:java */\nSELECT 1"},
		{"extra field", "/* sample:o2o:java:2:3 */\nSELECT 1"},
		{"unsafe command", "/* sample:o2o:two words:2 */\nSELECT 1"},
		{"unsafe component", "/* sample:o2o x:java:2 */\nSELECT 1"},
		{"literal", "SELECT '/* sample:o2o:java:2 */' AS value"},
		{"elsewhere", "-- comment\n/* sample:o2o:java:2 */\nSELECT 1"},
		{"missing newline", "/* sample:o2o:java:2 */SELECT 1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ref, body, ok := ParseReference("sample", tc.statement)
			if ok || !ref.IsZero() || body != tc.statement {
				t.Fatalf("noncanonical header accepted: %v, %q, %v", ref, body, ok)
			}
		})
	}
}
