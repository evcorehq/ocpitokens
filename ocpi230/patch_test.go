//go:build !functional && !integration

package ocpi230_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
	"github.com/evcorehq/ocpitokens/ocpi230"
)

const (
	lastUpdatedName = "last_updated"
	dateEnd         = `"last_updated":"2019-06-19T02:11:11Z"}`
	patchJSON       = `{"valid":false,` + dateEnd
	renamedJSON     = `{"country_code":"BE","party_id":"BEC","uid":"1",` +
		`"type":"OTHER",` + dateEnd
)

// newPatchFields returns the fields of a PATCH of the Token in tokenJSON.
func newPatchFields(tb testing.TB, body string) ocpi230.PatchTokenFields {
	tb.Helper()

	return ocpi230.PatchTokenFields{
		CountryCode: newToken(tb).CountryCode(),
		PartyId:     newToken(tb).PartyId(), TokenUid: newToken(tb).Uid(),
		Type: newToken(tb).Type(),
		Patch: must[ocpi230http.Patch[types.Token]](tb)(
			ocpi230http.NewPatch[types.Token]([]byte(body)),
		),
	}
}

func TestPatchToken_RoundTrips(t *testing.T) {
	t.Parallel()

	for _, body := range []string{
		patchJSON,
		`{"uid":"012345678","type":"APP_USER","country_code":"nl",` +
			`"party_id":null,` + dateEnd,
		`{"type":null,` + dateEnd,
	} {
		sent := must[ocpi230.PatchToken](t)(
			ocpi230.NewPatchToken(newPatchFields(t, body)),
		)
		checkRequest(
			t, sent, http.MethodPatch, tokenPath+appUserQuery, body,
		)
		checkRead(t, ocpi230.ParseReceiver, sent, tokenPath+appUserQuery)
	}
}

func TestPatchToken_ChangesTheStoredToken(t *testing.T) {
	t.Parallel()

	patch := must[ocpi230.PatchToken](t)(
		ocpi230.NewPatchToken(newPatchFields(t, patchJSON)),
	)

	got, err := patch.Patch().Apply(newToken(t))
	if err != nil || got.Value.Valid() ||
		got.Value.Whitelist() != types.WhitelistTypeAlways {
		t.Errorf(wantFormat, got.Value, err, patchJSON)
	}
}

func TestPatchToken_NeedsEachParameter(t *testing.T) {
	t.Parallel()

	var fields ocpi230.PatchTokenFields

	_, err := ocpi230.NewPatchToken(fields)
	checkFaults(
		t, err, types.ErrEmptyValue,
		countryCodeName, partyIdName, tokenUidName, lastUpdatedName,
	)

	got, err := ocpi230.ParseReceiver(
		http.MethodPatch, tokenPath, nil, []byte(`{"valid":false}`),
	)
	checkRefused(t, got, err, types.ErrEmptyValue)
	checkFaults(t, err, types.ErrEmptyValue, lastUpdatedName)
}

func TestPatchToken_CannotRenameAToken(t *testing.T) {
	t.Parallel()

	names := []string{countryCodeName, partyIdName, uidName, typeName}

	_, err := ocpi230.NewPatchToken(newPatchFields(t, renamedJSON))
	checkFaults(t, err, types.ErrInvalidValue, names...)

	got, err := ocpi230.ParseReceiver(
		http.MethodPatch, tokenPath, appUser(), []byte(renamedJSON),
	)
	checkRefused(t, got, err, types.ErrInvalidValue)
	checkFaults(t, err, types.ErrInvalidValue, names...)

	// Without the parameter, the type is RFID.
	got, err = ocpi230.ParseReceiver(
		http.MethodPatch, tokenPath, nil, []byte(`{"type":"OTHER",`+dateEnd),
	)
	checkRefused(t, got, err, types.ErrInvalidValue)
	checkFaults(t, err, types.ErrInvalidValue, typeName)
}

func TestPatchToken_NeedsATypeThatCanBeRead(t *testing.T) {
	t.Parallel()

	fields := newPatchFields(t, patchJSON)
	fields.Type = unreadableType

	_, err := ocpi230.NewPatchToken(fields)
	checkFaults(t, err, types.ErrInvalidValue, typeName)
}

func TestPatchToken_ReportsEveryFault(t *testing.T) {
	t.Parallel()

	const body = `{"uid":"1","type":1,"last_updated":1}`

	got, err := ocpi230.ParseReceiver(
		http.MethodPatch, "/NLD/TNM/012345678", nil, []byte(body),
	)
	checkRefused(t, got, err, types.ErrInvalidValue)
	checkFaults(
		t, err, types.ErrInvalidValue,
		countryCodeName, lastUpdatedName, uidName, typeName,
	)

	// A parameter that is wrong is not compared too.
	got, err = ocpi230.ParseReceiver(
		http.MethodPatch, tokenPath, url.Values{typeName: {"\n"}},
		[]byte(`{"type":"OTHER",`+dateEnd),
	)
	checkRefused(t, got, err, types.ErrInvalidValue)
	checkFaults(t, err, types.ErrInvalidValue, typeName)

	got, err = ocpi230.ParseReceiver(http.MethodPatch, tokenPath, nil, nil)
	checkRefused(t, got, err, ocpi230http.ErrInvalidJSON)
}
