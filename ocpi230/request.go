package ocpi230

import (
	"encoding/json"

	types "github.com/evcorehq/ocpi230types"
)

// Request is a request of the Tokens module. The types of this package
// implement it.
type Request interface {
	// Method returns the HTTP method, such as "GET".
	Method() string
	// URL returns the URL of the request. The endpoint is the URL of the
	// Tokens module in the version details of the other platform.
	//
	// It returns a [*types.ValidationError] if the endpoint was never set, if
	// a required parameter has no value, or if an identifier is "." or "..":
	// HTTP software removes such a segment, so the request would reach another
	// object. A parameter of the query that the endpoint has too is also an
	// error.
	URL(endpoint types.URL) (string, error)
	// Body returns the JSON of the body, or nil if the request has none. For a
	// request that was received, it is the JSON as received.
	Body() json.RawMessage

	// sealed keeps the list of types closed, so a type switch can be complete.
	sealed()
}

var (
	_ Request = (*GetList)(nil)
	_ Request = (*GetToken)(nil)
	_ Request = (*PatchToken)(nil)
	_ Request = (*PostAuthorize)(nil)
	_ Request = (*PutToken)(nil)
)
