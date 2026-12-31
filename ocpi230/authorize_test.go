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
	authorizePath = "/012345678/authorize"
	locationBody  = `{"location_id":"LOC1","evse_uids":["3256"]}`
	tokenUidName  = "token_uid"
	typeName      = "type"
	uidTooLong    = 37

	// unreadableType has a control character.
	unreadableType types.TokenType = "APP\nUSER"
)

// newUid returns the uid in authorizePath.
func newUid(tb testing.TB) types.CiString36 {
	tb.Helper()

	return must[types.CiString36](tb)(types.NewCiString36("012345678"))
}

// newLocation returns the LocationReferences in locationBody.
func newLocation(tb testing.TB) *types.LocationReferences {
	tb.Helper()

	decoded := must[ocpi230http.Decoded[types.LocationReferences]](tb)(
		ocpi230http.Decode[types.LocationReferences](
			json.RawMessage(locationBody),
		),
	)

	return &decoded.Value
}

func TestPostAuthorize_RoundTrips(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		fields     ocpi230.PostAuthorizeFields
		wantType   types.TokenType
		path, body string
	}{
		{
			ocpi230.PostAuthorizeFields{
				TokenUid: newUid(t),
				Type:     "", LocationReferences: nil,
			},
			types.TokenTypeRFID, authorizePath, "",
		},
		{
			ocpi230.PostAuthorizeFields{
				TokenUid:           newUid(t),
				Type:               types.TokenTypeAppUser,
				LocationReferences: newLocation(t),
			},
			types.TokenTypeAppUser,
			authorizePath + "?type=APP_USER", locationBody,
		},
	} {
		sent := must[ocpi230.PostAuthorize](t)(
			ocpi230.NewPostAuthorize(test.fields),
		)
		checkRequest(t, sent, http.MethodPost, test.path, test.body)
		checkRead(t, ocpi230.ParseSender, sent, test.path)

		if sent.TokenUid() != test.fields.TokenUid ||
			sent.Type() != test.wantType || !reflect.DeepEqual(
			sent.LocationReferences(), test.fields.LocationReferences,
		) {
			t.Errorf("got %v, want %v", sent, test.fields)
		}
	}
}

func TestPostAuthorize_NeedsAToken(t *testing.T) {
	t.Parallel()

	var fields ocpi230.PostAuthorizeFields

	_, err := ocpi230.NewPostAuthorize(fields)
	checkFaults(t, err, types.ErrEmptyValue, tokenUidName)
}

func TestPostAuthorize_KeepsTheReceivedBody(t *testing.T) {
	t.Parallel()

	body := []byte(`{ "location_id": "LOC1", "vendor": 1 }`)
	want := string(body)

	request, err := ocpi230.ParseSender(
		http.MethodPost, authorizePath, nil, body,
	)

	got, isPost := request.(ocpi230.PostAuthorize)
	if err != nil || !isPost {
		t.Fatalf("got %v, %v", request, err)
	}

	clear(body)
	clear(got.Body())

	if string(got.Body()) != want {
		t.Errorf("got %s, want %s", got.Body(), want)
	}

	checkUnknownCopied(t, got.Unknown)
}

func TestParseSender_ReportsEveryFault(t *testing.T) {
	t.Parallel()

	got, err := ocpi230.ParseSender(
		http.MethodPost, "//authorize", url.Values{typeName: {""}},
		[]byte(`{}`),
	)
	checkRefused(t, got, err, types.ErrEmptyValue)
	checkFaults(
		t, err, types.ErrEmptyValue, tokenUidName, typeName, "location_id",
	)

	_, err = ocpi230.ParseSender(
		http.MethodPost, slash+strings.Repeat("a", uidTooLong)+"/authorize",
		url.Values{typeName: {"RFID", "OTHER"}}, nil,
	)
	checkFaults(t, err, types.ErrInvalidValue, tokenUidName, typeName)
}

func TestParseSender_ReadsAnEscapedSuffix(t *testing.T) {
	t.Parallel()

	got := must[ocpi230.Request](t)(ocpi230.ParseSender(
		http.MethodPost, "/012345678/%61uthorize", nil, nil,
	))
	checkRequest(t, got, http.MethodPost, authorizePath, "")
}

// The type of the endpoint URL would name another Token, also if the request
// has no type.
func TestPostAuthorize_RefusesATypeInTheEndpoint(t *testing.T) {
	t.Parallel()

	for _, kind := range []types.TokenType{"", types.TokenTypeRFID} {
		sent := must[ocpi230.PostAuthorize](t)(
			ocpi230.NewPostAuthorize(ocpi230.PostAuthorizeFields{
				TokenUid: newUid(t),
				Type:     kind, LocationReferences: nil,
			}),
		)

		_, err := sent.URL(
			must[types.URL](t)(types.NewURL(endpoint + "?type=APP_USER")),
		)
		checkFaults(t, err, types.ErrInvalidValue, typeName)
	}
}

func TestPostAuthorize_KeepsTheQueryOfTheEndpoint(t *testing.T) {
	t.Parallel()

	sent := must[ocpi230.PostAuthorize](t)(
		ocpi230.NewPostAuthorize(ocpi230.PostAuthorizeFields{
			TokenUid: newUid(t),
			Type:     "", LocationReferences: nil,
		}),
	)

	got, err := sent.URL(
		must[types.URL](t)(types.NewURL(endpoint + "?country=NL")),
	)
	if want := endpoint + authorizePath + "?country=NL"; err != nil ||
		got != want {
		t.Errorf(wantFormat, got, err, want)
	}
}

func TestPostAuthorize_NeedsATypeThatCanBeRead(t *testing.T) {
	t.Parallel()

	_, err := ocpi230.NewPostAuthorize(ocpi230.PostAuthorizeFields{
		TokenUid: newUid(t), Type: unreadableType, LocationReferences: nil,
	})
	checkFaults(t, err, types.ErrInvalidValue, typeName)
}
