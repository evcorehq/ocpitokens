package ocpi230

import (
	"encoding/json"
	"net/http"
	"net/url"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230http/request"
	types "github.com/evcorehq/ocpi230types"
)

// GetList is the request for a page of the Tokens of an eMSP, on the Sender
// Interface.
//
// Spec: OCPI 2.3.0 Edition 2, Tokens, Sender Interface, GET Method.
type GetList struct {
	page ocpi230http.PageRequest
}

// NewGetList creates a [GetList]. Every parameter of page is optional.
func NewGetList(page ocpi230http.PageRequest) GetList {
	return GetList{page: page}
}

// Method returns "GET".
func (GetList) Method() string { return http.MethodGet }

// Page returns the parameters date_from, date_to, offset and limit.
func (g GetList) Page() ocpi230http.PageRequest { return g.page }

// URL returns the URL of the request. See [Request].
func (g GetList) URL(endpoint types.URL) (string, error) {
	query := url.Values{}
	g.page.Write(query)

	return request.URL(endpoint, nil, query)
}

// Body returns nil: a GET request has no body.
func (GetList) Body() json.RawMessage { return nil }

func (GetList) sealed() {}
