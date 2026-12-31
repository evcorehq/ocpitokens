//go:build !functional && !integration

package ocpi230_test

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
	"github.com/evcorehq/ocpitokens/ocpi230"
)

const (
	// noOffset asks for the first page.
	noOffset = 0
	pageSize = 100
)

// A CPO asks an eMSP for all its Tokens, 100 at a time.
func ExampleNewGetList() {
	endpoint, _ := types.NewURL("https://www.server.com/ocpi/2.3.0/tokens")
	limit := pageSize

	page, _ := ocpi230http.NewPageRequest(ocpi230http.PageRequestFields{
		DateFrom: nil, DateTo: nil, Offset: noOffset, Limit: &limit,
	})
	request := ocpi230.NewGetList(page)

	address, err := request.URL(endpoint)
	fmt.Println(request.Method(), address, err)
	// Output:
	// GET https://www.server.com/ocpi/2.3.0/tokens?limit=100 <nil>
}

// A CPO asks an eMSP if a driver can charge at one of its EVSEs.
func ExampleNewPostAuthorize() {
	endpoint, _ := types.NewURL("https://www.server.com/ocpi/2.3.0/tokens")
	tokenUid, _ := types.NewCiString36("012345678")
	locationId, _ := types.NewCiString36("LOC1")
	evseUid, _ := types.NewCiString36("3256")

	location, _ := types.NewLocationReferences(types.LocationReferencesFields{
		LocationId: locationId, EvseUids: []types.CiString36{evseUid},
	})

	request, err := ocpi230.NewPostAuthorize(ocpi230.PostAuthorizeFields{
		TokenUid: tokenUid, Type: types.TokenTypeRFID,
		LocationReferences: &location,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	address, err := request.URL(endpoint)
	fmt.Println(request.Method(), address, err)
	fmt.Println(string(request.Body()))
	// Output:
	// POST https://www.server.com/ocpi/2.3.0/tokens/012345678/authorize?type=RFID <nil>
	// {"location_id":"LOC1","evse_uids":["3256"]}
}

// An eMSP reads a request. The path is the part of the URL after its own
// endpoint URL.
func ExampleParseSender() {
	request, err := ocpi230.ParseSender(
		http.MethodPost, "/012345678/authorize",
		url.Values{"type": {"APP_USER"}}, nil,
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	switch request := request.(type) {
	case ocpi230.GetList:
		fmt.Println("the list", request.Page())
	case ocpi230.PostAuthorize:
		fmt.Println(request.TokenUid(), request.Type())
		fmt.Println("has a location:", request.LocationReferences() != nil)
	default:
		fmt.Println(request.Method())
	}
	// Output:
	// 012345678 APP_USER
	// has a location: false
}

// An eMSP asks a CPO for one of its Tokens. The CPO reads the request from the
// part of the URL after its own endpoint URL.
func ExampleNewGetToken() {
	endpoint, _ := types.NewURL("https://www.server.com/ocpi/2.3.0/tokens")
	countryCode, _ := types.NewCiString2("NL")
	partyId, _ := types.NewCiString3("TNM")
	tokenUid, _ := types.NewCiString36("012345678")

	sent, err := ocpi230.NewGetToken(ocpi230.GetTokenFields{
		CountryCode: countryCode, PartyId: partyId, TokenUid: tokenUid,
		Type: types.TokenTypeAppUser,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	address, err := sent.URL(endpoint)
	fmt.Println(sent.Method(), address, err)

	received, err := ocpi230.ParseReceiver(
		http.MethodGet, "/NL/TNM/012345678",
		url.Values{"type": {"APP_USER"}}, nil,
	)
	if get, isGet := received.(ocpi230.GetToken); isGet {
		fmt.Println(get.PartyId(), get.TokenUid(), get.Type(), err)
	}
	// Output:
	// GET https://www.server.com/ocpi/2.3.0/tokens/NL/TNM/012345678?type=APP_USER <nil>
	// TNM 012345678 APP_USER <nil>
}

// A CPO reads a Token that an eMSP sends. The Token in the body must be the one
// that the URL names. Without the parameter type, that is an RFID.
func ExampleParseReceiver() {
	body := []byte(`{
		"country_code": "NL", "party_id": "TNM", "uid": "012345678",
		"type": "RFID", "contract_id": "NL8ACC12E46L89",
		"issuer": "TheNewMotion", "valid": true, "whitelist": "ALWAYS",
		"last_updated": "2015-06-29T22:39:09Z"
	}`)

	request, err := ocpi230.ParseReceiver(
		http.MethodPut, "/NL/TNM/012345678", nil, body,
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	if put, isPut := request.(ocpi230.PutToken); isPut {
		fmt.Println(put.TokenUid(), put.Type(), put.Token().Whitelist())
	}
	// Output:
	// 012345678 RFID ALWAYS
}

// A CPO puts the changes of an eMSP on the Token that it has stored.
func ExamplePatchToken() {
	stored, err := ocpi230http.Decode[types.Token]([]byte(`{
		"country_code": "NL", "party_id": "TNM", "uid": "012345678",
		"type": "RFID", "contract_id": "NL8ACC12E46L89",
		"issuer": "TheNewMotion", "valid": true, "whitelist": "ALWAYS",
		"last_updated": "2015-06-29T22:39:09Z"
	}`))
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := ocpi230.ParseReceiver(
		http.MethodPatch, "/NL/TNM/012345678", nil,
		[]byte(`{"valid": false, "last_updated": "2019-06-19T02:11:11Z"}`),
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	if patch, isPatch := request.(ocpi230.PatchToken); isPatch {
		changed, err := patch.Patch().Apply(stored.Value)
		fmt.Println(changed.Value.Valid(), changed.Value.LastUpdated(), err)
	}
	// Output:
	// false 2019-06-19T02:11:11Z <nil>
}
