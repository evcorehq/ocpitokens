//go:build !unit && !integration

package ocpi230_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230http/message"
	types "github.com/evcorehq/ocpi230types"
	"github.com/evcorehq/ocpitokens/ocpi230"
)

const (
	endpointPath = "/ocpi/2.3.0/tokens"
	// hardPath has an identifier with a "/", a "?" and a "%".
	hardPath   = "/NL/TNM/A%2Fb%3Fc%25"
	references = `{"location_id":"LOC1"}`
	changes    = `{"valid":false,"last_updated":"2019-06-19T02:11:11Z"}`
)

// need returns value, or stops the test if there is an error.
func need[T any](t *testing.T) func(value T, err error) T {
	t.Helper()

	return func(value T, err error) T {
		t.Helper()

		if err != nil {
			t.Fatal(err)
		}

		return value
	}
}

// exchange sends the request to a server that reads it with read, and returns
// what the server read.
//
//nolint:ireturn // The request decides the type.
func exchange[R any](
	t *testing.T, sent message.Request,
	read func(received *http.Request) (R, error),
) R {
	t.Helper()

	var got R

	server := httptest.NewServer(http.StripPrefix(
		endpointPath, http.HandlerFunc(
			func(_ http.ResponseWriter, received *http.Request) {
				var err error

				got, err = read(received)
				if err != nil {
					t.Error(err)
				}
			},
		),
	))
	defer server.Close()

	created := need[*http.Request](t)(message.NewRequest(
		t.Context(), message.RequestFields{
			Endpoint: need[types.URL](t)(
				types.NewURL(server.URL + endpointPath),
			),
			Token: need[ocpi230http.CredentialsToken](t)(
				ocpi230http.NewCredentialsToken("example-token"),
			),
			Headers: message.Headers{
				IDs: need[ocpi230http.MessageIDs](t)(ocpi230http.NewMessageIDs(
					ocpi230http.MessageIDsFields{
						RequestId: "request-1", CorrelationId: "correlation-1",
					},
				)),
				Routing: ocpi230http.Routing{To: nil, From: nil},
			},
			Request: sent,
		},
	))

	response, err := server.Client().Do(created)
	if err != nil {
		t.Fatal(err)
	}

	err = response.Body.Close()
	if err != nil {
		t.Error(err)
	}

	return got
}

func TestHTTPRequest_ArrivesAsItWasSent(t *testing.T) {
	t.Parallel()

	query := need[url.Values](t)(url.ParseQuery("type=APP_USER"))

	for _, sent := range []ocpi230.Request{
		need[ocpi230.Request](t)(ocpi230.ParseSender(
			http.MethodGet, "", url.Values{"limit": {"10"}}, nil,
		)),
		need[ocpi230.Request](t)(ocpi230.ParseSender(
			http.MethodPost, "/A%2Fb/authorize", query, nil,
		)),
		need[ocpi230.Request](t)(ocpi230.ParseSender(
			http.MethodPost, "/A%2Fb/authorize", nil, []byte(references),
		)),
	} {
		got := exchange(t, sent, ocpi230.ReadSenderRequest)
		if !reflect.DeepEqual(got, sent) {
			t.Errorf("got %v, want %v", got, sent)
		}
	}

	for _, sent := range []ocpi230.Request{
		need[ocpi230.Request](t)(ocpi230.ParseReceiver(
			http.MethodGet, hardPath, nil, nil,
		)),
		need[ocpi230.Request](t)(ocpi230.ParseReceiver(
			http.MethodPatch, hardPath, query, []byte(changes),
		)),
	} {
		got := exchange(t, sent, ocpi230.ReadReceiverRequest)
		if !reflect.DeepEqual(got, sent) {
			t.Errorf("got %v, want %v", got, sent)
		}
	}
}

func TestHTTPRequest_RefusesAWrongMessage(t *testing.T) {
	t.Parallel()

	received := httptest.NewRequestWithContext(
		t.Context(), http.MethodPatch, hardPath, strings.NewReader(changes),
	)

	got, err := ocpi230.ReadReceiverRequest(received)
	if got != nil || !errors.Is(err, types.ErrEmptyValue) {
		t.Errorf("got %v, %v, want a missing Content-Type", got, err)
	}

	received = httptest.NewRequestWithContext(
		t.Context(), http.MethodGet, "/", nil,
	)
	received.URL.RawQuery = "date_from=%zz"

	got, err = ocpi230.ReadSenderRequest(received)
	if got != nil || !errors.Is(err, types.ErrInvalidValue) {
		t.Errorf("got %v, %v, want a wrong query", got, err)
	}
}
