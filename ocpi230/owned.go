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
	getSection = "Tokens, Receiver Interface, GET Method"
	putSection = "Tokens, Receiver Interface, PUT Method"

	uidName = "uid"
)

// target is the Token that a request to the Receiver Interface names, without
// its type.
type target struct {
	owner    request.Owner
	tokenUid types.CiString36
}

// readTarget returns the target in segments, which are targetSegments.
func readTarget(section string, segments []string) (target, error) {
	owner, ownerErr := request.ReadOwner(section, segments)
	tokenUid, tokenErr := request.Read(
		section, tokenParameter(segments[request.OwnerSegments]),
		types.NewCiString36,
	)

	return target{owner: owner, tokenUid: tokenUid},
		errors.Join(ownerErr, tokenErr)
}

// CountryCode returns the parameter country_code.
func (t target) CountryCode() types.CiString2 { return t.owner.CountryCode }

// PartyId returns the parameter party_id.
func (t target) PartyId() types.CiString3 { return t.owner.PartyId }

// TokenUid returns the parameter token_uid.
func (t target) TokenUid() types.CiString36 { return t.tokenUid }

// parameters returns every segment of the URL.
func (t target) parameters() []request.Parameter {
	return append(t.owner.Parameters(), tokenParameter(t.tokenUid.Value()))
}

func (target) sealed() {}

// GetTokenFields holds the fields of a [GetToken].
type GetTokenFields struct {
	// CountryCode is country_code, required: "Country code of the eMSP
	// requesting this GET from the CPO system."
	CountryCode types.CiString2
	// PartyId is party_id, required: "Party ID (Provider ID) of the eMSP
	// requesting this GET from the CPO system."
	PartyId types.CiString3
	// TokenUid is token_uid, required: "Token.uid of the Token object to
	// retrieve."
	TokenUid types.CiString36
	// Type is type: "Token.type of the Token to retrieve." If it is empty, the
	// URL does not have it, and it means RFID.
	Type types.TokenType
}

// GetToken is the request of an eMSP for one of its Tokens in the CPO system,
// on the Receiver Interface.
//
// Spec: OCPI 2.3.0 Edition 2, Tokens, Receiver Interface, GET Method.
type GetToken struct {
	target
	typeParameter
}

// NewGetToken creates a [GetToken]. It returns an error that joins one
// [*types.ValidationError] for each fault. A required parameter that is empty
// wraps [types.ErrEmptyValue]. A Type that [types.ParseTokenType] refuses wraps
// [types.ErrInvalidValue].
func NewGetToken(fields GetTokenFields) (GetToken, error) {
	named := target{
		owner: request.Owner{
			CountryCode: fields.CountryCode, PartyId: fields.PartyId,
		},
		tokenUid: fields.TokenUid,
	}

	kind, typeErr := newType(getSection, fields.Type)

	err := errors.Join(
		request.Require(getSection, named.parameters()...), typeErr,
	)
	if err != nil {
		return GetToken{}, err
	}

	return GetToken{target: named, typeParameter: kind}, nil
}

// Method returns "GET".
func (GetToken) Method() string { return http.MethodGet }

// URL returns the URL of the request. See [Request].
func (g GetToken) URL(endpoint types.URL) (string, error) {
	return request.URL(endpoint, g.parameters(), g.query())
}

// Body returns nil: a GET request has no body.
func (GetToken) Body() json.RawMessage { return nil }

// readGetToken creates a GetToken from a request that was received.
func readGetToken(segments []string, query url.Values) (GetToken, error) {
	named, pathErr := readTarget(getSection, segments)
	kind, typeErr := readType(getSection, query)

	return GetToken{target: named, typeParameter: kind},
		errors.Join(pathErr, typeErr)
}

// PutToken is the request of an eMSP to store a new Token or to replace one, on
// the Receiver Interface.
//
// Spec: OCPI 2.3.0 Edition 2, Tokens, Receiver Interface, PUT Method.
type PutToken struct {
	target
	typeParameter

	object ocpi230http.Decoded[types.Token]
	body   json.RawMessage
}

// NewPutToken creates a [PutToken]. The parameters of the URL come from the
// Token, because each one names the same value. The URL always has the type.
//
// It returns an error that joins one [*types.ValidationError] for each
// parameter that is empty, which wraps [types.ErrEmptyValue].
func NewPutToken(token types.Token) (PutToken, error) {
	named := targetOf(token)

	err := request.Require(putSection, append(
		named.parameters(), request.Parameter{
			Name: typeName, Type: tokenTypeType, Value: token.Type().String(),
		},
	)...)
	if err != nil {
		return PutToken{}, err
	}

	body, err := ocpi230http.Encode(token)
	if err != nil {
		return PutToken{}, err
	}

	return PutToken{
		target: named, typeParameter: typeParameter(token.Type()), body: body,
		object: ocpi230http.Decoded[types.Token]{Value: token, Unknown: nil},
	}, nil
}

// Method returns "PUT".
func (PutToken) Method() string { return http.MethodPut }

// Token returns the Token in the body.
func (p PutToken) Token() types.Token { return p.object.Value }

// Unknown returns the fields of a received body that the spec does not name.
func (p PutToken) Unknown() []ocpi230http.UnknownField {
	return request.CloneUnknown(p.object.Unknown)
}

// URL returns the URL of the request. See [Request].
func (p PutToken) URL(endpoint types.URL) (string, error) {
	return request.URL(endpoint, p.parameters(), p.query())
}

// Body returns the JSON of the Token. For a request that was received, it is
// the JSON as received.
func (p PutToken) Body() json.RawMessage { return slices.Clone(p.body) }

// targetOf returns the target that names the Token.
func targetOf(token types.Token) target {
	return target{
		owner: request.Owner{
			CountryCode: token.CountryCode(), PartyId: token.PartyId(),
		},
		tokenUid: token.Uid(),
	}
}

// match returns an error for each segment that is not the same in the Token.
func (t target) match(token types.Token) error {
	inBody := targetOf(token)

	return errors.Join(
		t.owner.Match(putSection, inBody.owner),
		request.Match(
			uidName, ciString36Type, putSection, t.tokenUid, inBody.tokenUid,
		),
	)
}

// readPutToken creates a PutToken from a request that was received.
func readPutToken(
	segments []string, query url.Values, body json.RawMessage,
) (PutToken, error) {
	named, pathErr := readTarget(putSection, segments)
	kind, typeErr := readType(putSection, query)
	object, bodyErr := ocpi230http.Decode[types.Token](body)

	var matchErr error

	// Without an object there is nothing to compare.
	if bodyErr == nil {
		matchErr = named.match(object.Value)
	}

	// Nor without a type.
	if bodyErr == nil && typeErr == nil {
		matchErr = errors.Join(
			matchErr, kind.match(putSection, object.Value.Type()),
		)
	}

	err := errors.Join(pathErr, typeErr, bodyErr, matchErr)
	if err != nil {
		return PutToken{}, err
	}

	return PutToken{
		target: named, typeParameter: kind, object: object,
		body: slices.Clone(body),
	}, nil
}
