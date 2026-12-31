package ocpi230

import (
	"net/url"

	"github.com/evcorehq/ocpi230http/request"
	types "github.com/evcorehq/ocpi230types"
)

const (
	typeName      = "type"
	tokenTypeType = "TokenType"
)

// typeParameter is the parameter type of a URL. It is empty if the URL does not
// have it.
type typeParameter types.TokenType

// newType returns the parameter type for a new request, or an error if the
// receiver could not read it.
func newType(section string, kind types.TokenType) (typeParameter, error) {
	return readType(section, typeParameter(kind).query())
}

// readType returns the parameter type of a query. The section is the one that
// lists it.
func readType(section string, query url.Values) (typeParameter, error) {
	found, err := request.ReadQuery(
		section, typeName, tokenTypeType, query, types.ParseTokenType,
	)

	return typeParameter(found), err
}

// Type returns the parameter type. "Default if omitted: RFID".
func (t typeParameter) Type() types.TokenType {
	if t == "" {
		return types.TokenTypeRFID
	}

	return types.TokenType(t)
}

// query returns the query of the URL. Without a type it has the name alone, so
// that request.URL refuses an endpoint URL with a type.
func (t typeParameter) query() url.Values {
	if t == "" {
		return url.Values{typeName: nil}
	}

	return url.Values{typeName: {string(t)}}
}

// match returns an error if the type in the body is not the type in the URL.
func (t typeParameter) match(section string, inBody types.TokenType) error {
	return request.Match(
		typeName, tokenTypeType, section, typeText(t.Type()), typeText(inBody),
	)
}

// matchField returns an error if the body of a PATCH has a type that is not the
// type in the URL.
func (t typeParameter) matchField(body request.Fields) error {
	return request.MatchField(patchSection, request.Field{
		Name: typeName, Type: tokenTypeType, Value: body.Field(typeName),
	}, typeText(t.Type()), readTypeText)
}

// typeText is a type that can be compared with that of the URL.
type typeText types.TokenType

// readTypeText creates a typeText. It returns the errors of ParseTokenType.
func readTypeText(value string) (typeText, error) {
	kind, err := types.ParseTokenType(value)

	return typeText(kind), err
}

// Value returns the text of the type.
func (t typeText) Value() string { return string(t) }

// Equal tells if both types are the same.
func (t typeText) Equal(other typeText) bool { return t == other }
