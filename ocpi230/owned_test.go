//go:build !functional && !integration

package ocpi230_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
	"github.com/evcorehq/ocpitokens/ocpi230"
)

const (
	//nolint:gosec // Not a credential.
	tokenPath = "/NL/TNM/012345678"
	tokenJSON = `{"country_code":"NL","party_id":"TNM","uid":"012345678",` +
		`"type":"APP_USER","contract_id":"NL8ACC12E46L89",` +
		`"issuer":"TheNewMotion","valid":true,"whitelist":"ALWAYS",` +
		`"last_updated":"2015-06-29T22:39:09Z"}`
	appUserQuery = "?type=APP_USER"

	countryCodeName = "country_code"
	partyIdName     = "party_id"
	uidName         = "uid"

	once = 1
)

// newToken returns the Token in tokenJSON.
func newToken(tb testing.TB) types.Token {
	tb.Helper()

	return must[ocpi230http.Decoded[types.Token]](tb)(
		ocpi230http.Decode[types.Token](json.RawMessage(tokenJSON)),
	).Value
}

// appUser returns the query in appUserQuery.
func appUser() url.Values {
	return url.Values{typeName: {types.TokenTypeAppUser.String()}}
}

func TestGetToken_RoundTrips(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		kind, want types.TokenType
		query      string
	}{
		{"", types.TokenTypeRFID, ""},
		{types.TokenTypeAppUser, types.TokenTypeAppUser, appUserQuery},
	} {
		sent := must[ocpi230.GetToken](t)(ocpi230.NewGetToken(
			ocpi230.GetTokenFields{
				CountryCode: newToken(t).CountryCode(),
				PartyId:     newToken(t).PartyId(),
				TokenUid:    newToken(t).Uid(), Type: test.kind,
			},
		))
		checkRequest(t, sent, http.MethodGet, tokenPath+test.query, "")

		if sent.CountryCode().Value() != "NL" ||
			sent.PartyId().Value() != "TNM" ||
			sent.TokenUid() != newToken(t).Uid() || sent.Type() != test.want {
			t.Errorf("got %v", sent)
		}

		checkRead(t, ocpi230.ParseReceiver, sent, tokenPath+test.query)
	}
}

func TestGetToken_NeedsATypeThatCanBeRead(t *testing.T) {
	t.Parallel()

	_, err := ocpi230.NewGetToken(ocpi230.GetTokenFields{
		CountryCode: must[types.CiString2](t)(types.NewCiString2("NL")),
		PartyId:     must[types.CiString3](t)(types.NewCiString3("TNM")),
		TokenUid:    newUid(t),
		Type:        unreadableType,
	})
	checkFaults(t, err, types.ErrInvalidValue, typeName)
}

func TestReceiver_NeedsEachParameter(t *testing.T) {
	t.Parallel()

	var fields ocpi230.GetTokenFields

	names := []string{countryCodeName, partyIdName, tokenUidName, typeName}

	_, err := ocpi230.NewGetToken(fields)
	checkFaults(
		t, err, types.ErrEmptyValue,
		countryCodeName, partyIdName, tokenUidName,
	)

	_, err = ocpi230.NewPutToken(types.Token{})
	checkFaults(t, err, types.ErrEmptyValue, names...)

	got, err := ocpi230.ParseReceiver(
		http.MethodGet, "///", url.Values{typeName: {""}}, nil,
	)
	checkRefused(t, got, err, types.ErrEmptyValue)
	checkFaults(t, err, types.ErrEmptyValue, names...)
}

func TestPutToken_RoundTrips(t *testing.T) {
	t.Parallel()

	sent := must[ocpi230.PutToken](t)(ocpi230.NewPutToken(newToken(t)))
	checkRequest(
		t, sent, http.MethodPut, tokenPath+appUserQuery, tokenJSON,
	)

	checkRead(t, ocpi230.ParseReceiver, sent, tokenPath+appUserQuery)
}

func TestPutToken_KeepsTheReceivedBody(t *testing.T) {
	t.Parallel()

	const path = "/nl/tnm/012345678"

	body := strings.Replace(tokenJSON, `{`, `{ "vendor": 1, `, once)

	// The case of an identifier makes no difference.
	received := must[ocpi230.Request](t)(
		ocpi230.ParseReceiver(
			http.MethodPut, path, appUser(), []byte(body),
		),
	)
	checkRequest(t, received, http.MethodPut, path+appUserQuery, body)

	got, isPut := received.(ocpi230.PutToken)
	if !isPut || !reflect.DeepEqual(got.Token(), newToken(t)) {
		t.Errorf("got %v", received)
	}

	checkUnknownCopied(t, got.Unknown)
}

func TestPutToken_RefusesAnotherObject(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		path  string
		query url.Values
		names []string
	}{
		{
			"/BE/BEC/1",
			url.Values{typeName: {"OTHER"}},
			[]string{countryCodeName, partyIdName, uidName, typeName},
		},
		{"/NL/TNM/1", appUser(), []string{uidName}},
		// Without the parameter, the type is RFID.
		{tokenPath, nil, []string{typeName}},
		// A parameter that is wrong is not compared too.
		{
			"/NLD/TNM/012345678",
			url.Values{typeName: {"\n"}},
			[]string{countryCodeName, typeName},
		},
	} {
		got, err := ocpi230.ParseReceiver(
			http.MethodPut, test.path, test.query, []byte(tokenJSON),
		)
		checkRefused(t, got, err, types.ErrInvalidValue)
		checkFaults(t, err, types.ErrInvalidValue, test.names...)
	}
}

func TestPutToken_IsAnRFIDTokenWithoutAType(t *testing.T) {
	t.Parallel()

	body := strings.Replace(tokenJSON, "APP_USER", "RFID", once)

	got := must[ocpi230.Request](t)(ocpi230.ParseReceiver(
		http.MethodPut, tokenPath, nil, []byte(body),
	))
	checkRequest(t, got, http.MethodPut, tokenPath, body)
}

func TestParseReceiver_RefusesOtherRequests(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		method, path string
		want         error
	}{
		{http.MethodGet, "/NL/TNM", ocpi230http.ErrUnknownRequest},
		{
			http.MethodPut, tokenPath + "/authorize",
			ocpi230http.ErrUnknownRequest,
		},
		{http.MethodPost, tokenPath, ocpi230http.ErrMethodNotAllowed},
		{http.MethodDelete, tokenPath, ocpi230http.ErrMethodNotAllowed},
		{http.MethodPut, tokenPath, ocpi230http.ErrInvalidJSON},
	} {
		got, err := ocpi230.ParseReceiver(test.method, test.path, nil, nil)
		checkRefused(t, got, err, test.want)
	}
}

func FuzzParseReceiver(f *testing.F) {
	f.Add(http.MethodGet, tokenPath, "", "")
	f.Add(http.MethodGet, "/NL/TNM/..", "type=%25", "")
	f.Add(http.MethodPut, tokenPath, "type=APP_USER", tokenJSON)

	f.Add(http.MethodPatch, tokenPath, "type=APP_USER", renamedJSON)
	f.Add(http.MethodPatch, tokenPath, "", patchJSON)
	f.Fuzz(checkParser(ocpi230.ParseReceiver))
}

// Without a type the URL would name an RFID, which is not the Token.
func TestPutToken_NeedsAType(t *testing.T) {
	t.Parallel()

	decoded := must[ocpi230http.Decoded[types.Token]](t)(
		ocpi230http.Decode[types.Token]([]byte(
			strings.Replace(tokenJSON, `"APP_USER"`, `""`, once),
		)),
	)

	_, err := ocpi230.NewPutToken(decoded.Value)
	checkFaults(t, err, types.ErrEmptyValue, typeName)
}

// checkUnknownCopied fails the test unless a request returns the one unknown
// field vendor, and keeps it when a caller changes the result.
func checkUnknownCopied(
	t *testing.T, unknown func() []ocpi230http.UnknownField,
) {
	t.Helper()

	const twice = 2

	want := []ocpi230http.UnknownField{
		{Path: "vendor", Value: json.RawMessage("1")},
	}

	for range twice {
		got := unknown()
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}

		for _, field := range got {
			clear(field.Value)
		}
	}
}
