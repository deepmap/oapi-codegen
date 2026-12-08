// Package responsesdirectcustommarshal verifies that a strict-server response
// whose JSON body is a bare type (a date-time string, or an x-go-type) is
// written through that type's own MarshalJSON. The generated envelope is a
// defined type, which has an empty method set, so Visit<Op>Response has to
// marshal the underlying type rather than the envelope.
package responsesdirectcustommarshal

//go:generate go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen --config=config.yaml spec.yaml
