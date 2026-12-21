package converter

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

//revive:disable:cognitive-complexity
func TestUnmarshalJsonStringAndArrayToArray(t *testing.T) {
	var testcases = []struct {
		in  string
		out jsonStatements
		err error
	}{
		// behaving as an array
		{`[]`, jsonStatements{}, nil},
		{`[{"Sid":"helloworld"}]`, jsonStatements{jsonStatement{Sid: "helloworld"}}, nil},

		// behaving as an array - errors
		{`[{"Sid":"helloworld"}`, nil, &json.SyntaxError{}},
		{`["helloworld"]`, nil, &json.UnmarshalTypeError{Type: reflect.TypeOf(jsonStatement{})}},

		// behaving as a single statement
		{`{"Sid":"helloworld"}`, jsonStatements{jsonStatement{Sid: "helloworld"}}, nil},
		// behaving as a single statement - errors
		{`{"Sid":42}`, nil, &json.UnmarshalTypeError{Type: reflect.TypeOf("")}},
	}

	for _, testcase := range testcases {
		t.Run(testcase.in, func(t *testing.T) {
			var out jsonStatements
			err := json.Unmarshal([]byte(testcase.in), &out)

			switch expected := testcase.err.(type) {
			case nil:
				if assert.NoError(t, err) {
					assert.Equal(t, testcase.out, out)
				}
			case *json.SyntaxError:
				var syntaxErr *json.SyntaxError
				assert.ErrorAs(t, err, &syntaxErr)
			case *json.UnmarshalTypeError:
				var typeErr *json.UnmarshalTypeError
				if assert.ErrorAs(t, err, &typeErr) {
					assert.Equal(t, expected.Type, typeErr.Type)
				}
			default:
				t.Fatalf("unsupported expected error type: %T", expected)
			}
		})
	}
}
func TestEscapeHclSnippetsInThem(t *testing.T) {
	var testcases = []struct {
		in  string
		out string
	}{
		// no escaping
		{`"arn:aws:s3:::foo"`, `"arn:aws:s3:::foo"`},
		// multiple hcl snippets
		{`"foo${var.bar}", "foo${var.baz}"`, `"foo${var.bar}", "foo${var.baz}"`},
		// single escape
		{`"arn:aws:s3:::foo/${join("/",local.path_elements)}"`, `"arn:aws:s3:::foo/${join(\"/\",local.path_elements)}"`},
		// ${ unclosed parens should be ignored
		{`hello${world`, `hello${world`},
		// $ at end of string
		{`US$`, `US$`},
		// ${ at end of string
		{`hello${`, `hello${`},
		// nested expressions
		{`"foo${join("/${var.sep}",local.bar)}"`, `"foo${join(\"/${var.sep}\",local.bar)}"`},
		{`"foo${join("/${chomp("foo")}",local.bar)}"`, `"foo${join(\"/${chomp(\"foo\")}\",local.bar)}"`},
		// unbalanced curly braces
		{"}", "}"},
		{"${}}", "${}}"},
	}

	for _, testcase := range testcases {
		t.Run(testcase.in, func(t *testing.T) {
			out := escapeHclSnippetsInJSON([]byte(testcase.in))

			assert.Equal(t, testcase.out, string(out))
		})
	}
}
