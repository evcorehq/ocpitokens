package ocpi230

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230http/request"
	types "github.com/evcorehq/ocpi230types"
)

const (
	patchSection    = "Tokens, Receiver Interface, PATCH Method"
	lastUpdatedName = "last_updated"
)

// PatchTokenFields holds the fields of a [PatchToken].
type PatchTokenFields struct {
	// CountryCode is country_code, required: the country code of the eMSP.
	CountryCode types.CiString2
	// PartyId is party_id, required: the party ID of the eMSP.
	PartyId types.CiString3
	// TokenUid is token_uid, required: the uid of the Token to change.
	TokenUid types.CiString36
	// Type is type: the type of the Token to change. If it is empty, the URL
	// does not have it, and it means RFID.
	Type types.TokenType
	// Patch holds the fields of the Token that change. It is required.
	Patch ocpi230http.Patch[types.Token]
}

// PatchToken is the request of an eMSP to change fields of a Token, on the
// Receiver Interface.
//
// Spec: OCPI 2.3.0 Edition 2, Tokens, Receiver Interface, PATCH Method.
type PatchToken struct {
	target
	typeParameter

	changes ocpi230http.Patch[types.Token]
}

// NewPatchToken creates a [PatchToken].
//
// It returns an error that joins one [*types.ValidationError] for each fault. A
// required parameter that is empty, or a Patch that was never set, wraps
// [types.ErrEmptyValue]. A Type that [types.ParseTokenType] refuses wraps
// [types.ErrInvalidValue]. A country_code, a party_id, a uid or a type in the
// Patch that is not the same as the parameter wraps [types.ErrInvalidValue].
func NewPatchToken(fields PatchTokenFields) (PatchToken, error) {
	named := target{
		owner: request.Owner{
			CountryCode: fields.CountryCode, PartyId: fields.PartyId,
		},
		tokenUid: fields.TokenUid,
	}
	kind, typeErr := newType(patchSection, fields.Type)
	matchErr := named.matchFields(fields.Patch)

	// Without a type that is valid, there is nothing to compare.
	if typeErr == nil {
		matchErr = errors.Join(matchErr, kind.matchField(fields.Patch))
	}

	err := errors.Join(
		request.Require(patchSection, append(
			named.parameters(), request.Parameter{
				Name: lastUpdatedName, Type: "DateTime",
				Value: string(fields.Patch.Field(lastUpdatedName)),
			},
		)...),
		typeErr, matchErr,
	)
	if err != nil {
		return PatchToken{}, err
	}

	return PatchToken{
		target: named, typeParameter: kind, changes: fields.Patch,
	}, nil
}

// Method returns "PATCH".
func (PatchToken) Method() string { return http.MethodPatch }

// URL returns the URL of the request. See [Request].
func (p PatchToken) URL(endpoint types.URL) (string, error) {
	return request.URL(endpoint, p.parameters(), p.query())
}

// Body returns the JSON of the fields that change. For a request that was
// received, it is the JSON as received.
func (p PatchToken) Body() json.RawMessage { return p.changes.Body() }

// Patch returns the fields that change. Its Apply method puts them on the
// stored Token.
func (p PatchToken) Patch() ocpi230http.Patch[types.Token] {
	return p.changes
}

// matchFields returns an error for each identifier in the body of a PATCH that
// is not the same as in the URL.
func (t target) matchFields(body request.Fields) error {
	return errors.Join(
		t.owner.MatchFields(patchSection, body),
		request.MatchField(patchSection, request.Field{
			Name: uidName, Type: ciString36Type, Value: body.Field(uidName),
		}, t.tokenUid, types.NewCiString36),
	)
}

// readPatchToken creates a PatchToken from a request that was received.
func readPatchToken(
	segments []string, query url.Values, body json.RawMessage,
) (PatchToken, error) {
	named, pathErr := readTarget(patchSection, segments)
	kind, typeErr := readType(patchSection, query)
	changes, bodyErr := ocpi230http.NewPatch[types.Token](body)

	fields := request.Fields(changes)
	if bodyErr != nil {
		fields = request.RefusedFields(body, bodyErr)
	}

	matchErr := named.matchFields(fields)

	// Without a type in the URL that is valid, there is nothing to compare.
	if typeErr == nil {
		matchErr = errors.Join(matchErr, kind.matchField(fields))
	}

	err := errors.Join(pathErr, typeErr, bodyErr, matchErr)
	if err != nil {
		return PatchToken{}, err
	}

	return PatchToken{
		target: named, typeParameter: kind, changes: changes,
	}, nil
}
