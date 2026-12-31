package ocpi230

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"slices"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230http/request"
	types "github.com/evcorehq/ocpi230types"
)

const (
	tokenUidName     = "token_uid"
	ciString36Type   = "CiString(36)"
	authorizeSegment = "authorize"
	authorizeSection = "Tokens, Sender Interface, POST Method"
	noBytes          = 0
)

// PostAuthorizeFields holds the fields of a [PostAuthorize].
type PostAuthorizeFields struct {
	// TokenUid is token_uid, required: "Token.uid of the Token for which
	// authorization is requested."
	TokenUid types.CiString36
	// Type is type: "Token.type of the Token for which this authorization is."
	// If it is empty, the URL does not have it, and it means RFID.
	Type types.TokenType
	// LocationReferences is the "Location and EVSEs for which the Token is
	// requested to be authorized", or nil.
	LocationReferences *types.LocationReferences
}

// PostAuthorize is the request of a CPO to "Do a 'real-time' authorization
// request to the eMSP system", on the Sender Interface. The response holds a
// [types.AuthorizationInfo].
//
// An eMSP that does not know the Token answers with the HTTP status 404 and the
// OCPI status 2004, without data. If it needs the LocationReferences and they
// are missing, it answers with the OCPI status 2002.
//
// Spec: OCPI 2.3.0 Edition 2, Tokens, Sender Interface, POST Method.
type PostAuthorize struct {
	typeParameter

	tokenUid types.CiString36
	// object holds the LocationReferences if there is a body.
	object ocpi230http.Decoded[types.LocationReferences]
	body   json.RawMessage
}

// NewPostAuthorize creates a [PostAuthorize]. It returns a
// [*types.ValidationError] that wraps [types.ErrEmptyValue] if TokenUid is
// empty, or [types.ErrInvalidValue] if [types.ParseTokenType] refuses Type, and
// the errors of ocpi230http.Encode for the LocationReferences.
func NewPostAuthorize(fields PostAuthorizeFields) (PostAuthorize, error) {
	var (
		object  ocpi230http.Decoded[types.LocationReferences]
		body    json.RawMessage
		bodyErr error
	)

	if fields.LocationReferences != nil {
		object.Value = *fields.LocationReferences
		body, bodyErr = ocpi230http.Encode(object.Value)
	}

	kind, typeErr := newType(authorizeSection, fields.Type)

	err := errors.Join(
		request.Require(
			authorizeSection, tokenParameter(fields.TokenUid.Value()),
		),
		typeErr, bodyErr,
	)
	if err != nil {
		return PostAuthorize{}, err
	}

	return PostAuthorize{
		typeParameter: kind, tokenUid: fields.TokenUid,
		object: object, body: body,
	}, nil
}

// Method returns "POST".
func (PostAuthorize) Method() string { return http.MethodPost }

// TokenUid returns the parameter token_uid.
func (p PostAuthorize) TokenUid() types.CiString36 { return p.tokenUid }

// LocationReferences returns the LocationReferences in the body, or nil if the
// request has no body.
func (p PostAuthorize) LocationReferences() *types.LocationReferences {
	if p.body == nil {
		return nil
	}

	return &p.object.Value
}

// Unknown returns the fields of a received body that the spec does not name.
func (p PostAuthorize) Unknown() []ocpi230http.UnknownField {
	return request.CloneUnknown(p.object.Unknown)
}

// URL returns the URL of the request. See [Request].
func (p PostAuthorize) URL(endpoint types.URL) (string, error) {
	return request.URL(endpoint, []request.Parameter{
		tokenParameter(p.tokenUid.Value()),
		{Name: authorizeSegment, Type: "", Value: authorizeSegment},
	}, p.query())
}

// Body returns the JSON of the LocationReferences, or nil. For a request that
// was received, it is the JSON as received.
func (p PostAuthorize) Body() json.RawMessage { return slices.Clone(p.body) }

func (PostAuthorize) sealed() {}

// tokenParameter returns the parameter token_uid.
func tokenParameter(value string) request.Parameter {
	return request.Parameter{
		Name: tokenUidName, Type: ciString36Type, Value: value,
	}
}

// readPostAuthorize reads a POST request to the Sender Interface. The tokenUid
// is the segment of the path, still escaped.
func readPostAuthorize(
	tokenUid string, query url.Values, body json.RawMessage,
) (PostAuthorize, error) {
	named, pathErr := request.Read(
		authorizeSection, tokenParameter(tokenUid), types.NewCiString36,
	)
	kind, typeErr := readType(authorizeSection, query)

	var (
		object  ocpi230http.Decoded[types.LocationReferences]
		bodyErr error
	)

	// The body is optional.
	if len(body) == noBytes {
		body = nil
	} else {
		object, bodyErr = ocpi230http.Decode[types.LocationReferences](body)
	}

	err := errors.Join(pathErr, typeErr, bodyErr)
	if err != nil {
		return PostAuthorize{}, err
	}

	return PostAuthorize{
		typeParameter: kind, tokenUid: named, object: object,
		body: slices.Clone(body),
	}, nil
}
