//go:build !functional && !integration

package ocpi230_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
	"github.com/evcorehq/ocpitokens/ocpi230"
)

const (
	endpoint  = "https://www.server.com/ocpi/2.3.0/tokens"
	limitName = "limit"
	slash     = "/"

	wantFormat = "got %v, %v, want %v"
)

// must returns value, or stops the test if there is an error.
func must[T any](tb testing.TB) func(value T, err error) T {
	tb.Helper()

	return func(value T, err error) T {
		tb.Helper()

		if err != nil {
			tb.Fatal(err)
		}

		return value
	}
}

// checkFaults checks that err holds one error for each of fields, in order,
// that wraps sentinel.
func checkFaults(t *testing.T, err, sentinel error, fields ...string) {
	t.Helper()

	if !slices.EqualFunc(
		types.ValidationErrors(err), fields,
		func(fault *types.ValidationError, field string) bool {
			return fault.Field == field && errors.Is(fault, sentinel)
		},
	) {
		t.Errorf("got %v, want %v for %q", err, sentinel, fields)
	}
}

// checkRequest checks the method, the URL and the body of a request.
func checkRequest(
	t *testing.T, got ocpi230.Request, method, path, body string,
) {
	t.Helper()

	text, err := got.URL(must[types.URL](t)(types.NewURL(endpoint)))
	if err != nil || text != endpoint+path {
		t.Errorf("got the URL %s, %v, want %s", text, err, endpoint+path)
	}

	if got.Method() != method || string(got.Body()) != body {
		t.Errorf("got %s, %s", got.Method(), got.Body())
	}
}

// checkRefused checks that there is no request, and that err is one of kinds.
func checkRefused(
	t *testing.T, got ocpi230.Request, err error, kinds ...error,
) {
	t.Helper()

	if got != nil || !slices.ContainsFunc(
		kinds, func(kind error) bool { return errors.Is(err, kind) },
	) {
		t.Errorf("got %v with the error %v, want %v", got, err, kinds)
	}
}

// parser is ParseSender or ParseReceiver.
type parser = func(
	method, path string, query url.Values, body json.RawMessage,
) (ocpi230.Request, error)

// checkRead reads path, with its query, and the body of want with parse, and
// checks that this gives want.
func checkRead(t *testing.T, parse parser, want ocpi230.Request, path string) {
	t.Helper()

	address := must[*url.URL](t)(url.Parse(endpoint + path))

	got, err := parse(
		want.Method(), strings.TrimPrefix(
			address.EscapedPath(), "/ocpi/2.3.0/tokens",
		), address.Query(), want.Body(),
	)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf(wantFormat, got, err, want)
	}
}

func TestGetList_KeepsThePage(t *testing.T) {
	t.Parallel()

	for _, path := range []string{
		"", "?date_from=2019-01-28T12%3A00%3A00Z&limit=100",
	} {
		address := must[*url.URL](t)(url.Parse(path))
		page := must[ocpi230http.PageRequest](t)(
			ocpi230http.ParsePageRequest(address.Query()),
		)
		sent := ocpi230.NewGetList(page)
		checkRequest(t, sent, http.MethodGet, path, "")
		checkRead(t, ocpi230.ParseSender, sent, path)
		checkRead(t, ocpi230.ParseSender, sent, slash+path)

		if !reflect.DeepEqual(sent.Page(), page) {
			t.Errorf("got the page %v, want %v", sent.Page(), page)
		}
	}
}

// The request says that it starts at offset 0, so its URL must say so too.
func TestGetList_RefusesAnEndpointWithAPage(t *testing.T) {
	t.Parallel()

	sent := ocpi230.NewGetList(ocpi230http.PageRequest{})
	address := must[types.URL](t)(types.NewURL(endpoint + "?offset=100"))

	text, err := sent.URL(address)
	if text != "" || !errors.Is(err, types.ErrInvalidValue) {
		t.Errorf("got %q, %v", text, err)
	}
}

func TestParseSender_ReportsAParameterThatIsWrong(t *testing.T) {
	t.Parallel()

	got, err := ocpi230.ParseSender(
		http.MethodGet, "", url.Values{limitName: {"x"}}, nil,
	)
	checkRefused(t, got, err, types.ErrInvalidValue)
	checkFaults(t, err, types.ErrInvalidValue, limitName)
}

func TestParseSender_RefusesOtherRequests(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		method, path, body string
		want               error
	}{
		{http.MethodPost, "", "", ocpi230http.ErrMethodNotAllowed},
		{
			http.MethodGet, authorizePath, "",
			ocpi230http.ErrMethodNotAllowed,
		},
		{http.MethodPost, "/1", "", ocpi230http.ErrUnknownRequest},
		{http.MethodPost, "/1/other", "", ocpi230http.ErrUnknownRequest},
		{http.MethodPost, "/1/%zz", "", ocpi230http.ErrUnknownRequest},
		{
			http.MethodPost, authorizePath + slash, "",
			ocpi230http.ErrUnknownRequest,
		},
		{http.MethodPost, authorizePath, "{", ocpi230http.ErrInvalidJSON},
	} {
		got, err := ocpi230.ParseSender(
			test.method, test.path, nil, []byte(test.body),
		)
		checkRefused(t, got, err, test.want)
	}
}

func FuzzParseSender(f *testing.F) {
	f.Add(http.MethodGet, "", "limit=1", "")
	f.Add(http.MethodGet, slash, "limit=1&limit=2", "")
	f.Add(http.MethodPost, authorizePath, "type=RFID", locationBody)
	f.Add(http.MethodPost, "/%2F/authorize", "type=%25", "")
	f.Add(http.MethodPost, "/../authorize", "type=", `{"a":null}`)

	f.Fuzz(checkParser(ocpi230.ParseSender))
}

// checkParser returns the check of a fuzz test: parse returns one of the errors
// that it lists, or a request that is the same after it is built and read.
func checkParser(
	parse parser,
) func(t *testing.T, method, path, rawQuery, body string) {
	return func(t *testing.T, method, path, rawQuery, body string) {
		t.Helper()

		query, err := url.ParseQuery(rawQuery)
		if err != nil {
			return
		}

		got, err := parse(method, path, query, []byte(body))
		if err != nil {
			checkRefused(t, got, err, parseErrors()...)

			return
		}

		if text, sent := buildURL(t, got); sent {
			checkRead(t, parse, got, strings.TrimPrefix(text, endpoint))
		}
	}
}

// parseErrors returns the errors that ParseSender and ParseReceiver list.
func parseErrors() []error {
	return []error{
		ocpi230http.ErrUnknownRequest, ocpi230http.ErrMethodNotAllowed,
		types.ErrEmptyValue, types.ErrInvalidValue, ocpi230http.ErrInvalidJSON,
	}
}

// buildURL returns the URL of a request that was read. It returns false if the
// request has an identifier "." or "..", which can be read, but not sent.
func buildURL(t *testing.T, got ocpi230.Request) (string, bool) {
	t.Helper()

	text, err := got.URL(must[types.URL](t)(types.NewURL(endpoint)))
	if err == nil {
		return text, true
	}

	checkRefused(t, nil, err, types.ErrInvalidValue)

	if slices.ContainsFunc(
		types.ValidationErrors(err), func(fault *types.ValidationError) bool {
			return fault.Value != "." && fault.Value != ".."
		},
	) {
		t.Errorf("got %v, want only faults of dot segments", err)
	}

	return "", false
}
