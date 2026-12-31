//go:build !unit && !integration

package ocpi230_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230http/message"
	types "github.com/evcorehq/ocpi230types"
	"github.com/evcorehq/ocpitokens/ocpi230"
)

// authorize answers a request with an authorization, as an eMSP does.
func authorize(writer http.ResponseWriter, received *http.Request) {
	headers, err := message.ParseHeaders(received.Header)
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := ocpi230.ReadSenderRequest(received)
	if err != nil {
		fmt.Println(err)

		return
	}

	if request, ok := request.(ocpi230.PostAuthorize); ok {
		fmt.Println("the CPO asks for", request.TokenUid())
	}

	timestamp, _ := types.NewDateTime("2019-06-24T13:00:00Z")

	info, err := ocpi230http.Decode[types.AuthorizationInfo]([]byte(`{
		"allowed": "ALLOWED",
		"token": {
			"country_code": "NL", "party_id": "TNM", "uid": "012345678",
			"type": "RFID", "contract_id": "NL8ACC12E46L89",
			"issuer": "TheNewMotion", "valid": true, "whitelist": "ALLOWED",
			"last_updated": "2015-06-29T22:39:09Z"
		}
	}`))
	if err != nil {
		fmt.Println(err)

		return
	}

	response, err := message.NewObjectResponse(
		message.ObjectResponseFields[types.AuthorizationInfo]{
			Headers: headers.Reply(), Object: info.Value, Timestamp: timestamp,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	err = response.Write(writer)
	if err != nil {
		fmt.Println(err)
	}
}

// An eMSP reads an authorization request and answers it. The CPO reads the
// answer. http.StripPrefix removes the path of the endpoint URL.
func ExampleReadSenderRequest() {
	received := httptest.NewRequestWithContext(
		context.Background(), http.MethodPost,
		"/ocpi/2.3.0/tokens/012345678/authorize", nil,
	)
	received.Header.Set("X-Request-ID", "request-1")
	received.Header.Set("X-Correlation-ID", "correlation-1")

	sent, _ := message.ParseHeaders(received.Header)
	recorder := httptest.NewRecorder()

	http.StripPrefix(
		"/ocpi/2.3.0/tokens", http.HandlerFunc(authorize),
	).ServeHTTP(recorder, received)

	response, err := message.ReadResponse(recorder.Result(), sent)
	if err != nil {
		fmt.Println(err)

		return
	}

	info, err := message.ObjectIn[types.AuthorizationInfo](response)
	fmt.Println("the eMSP answers", info.Value.Allowed(), err)
	// Output:
	// the CPO asks for 012345678
	// the eMSP answers ALLOWED <nil>
}
