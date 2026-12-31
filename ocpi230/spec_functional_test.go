//go:build !unit && !integration

package ocpi230_test

import (
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"

	types "github.com/evcorehq/ocpi230types"
	"github.com/evcorehq/ocpitokens/ocpi230"
)

const (
	allExamples = -1
	urlGroup    = 1
	moduleName  = "/tokens"
)

// TestSpecURLs reads every example URL of the Sender Interface in the Tokens
// chapter and builds the same URL again.
func TestSpecURLs(t *testing.T) {
	t.Parallel()

	const (
		lists          = 4
		authorizations = 2
	)

	chapter, err := os.ReadFile("testdata/spec/mod_tokens.asciidoc")
	if err != nil {
		t.Fatal(err)
	}

	_, sender, found := strings.Cut(
		string(chapter), "\n==== Sender Interface\n",
	)
	if !found {
		t.Fatal("the chapter has no Sender Interface")
	}

	examples := regexp.MustCompile("`\\+(https://.*)\\+`").
		FindAllStringSubmatch(sender, allExamples)

	counts := map[string]int{}

	for _, example := range examples {
		counts[checkURL(t, example[urlGroup])]++
	}

	if counts[http.MethodGet] != lists ||
		counts[http.MethodPost] != authorizations {
		t.Errorf("got %v", counts)
	}
}

// TestSpecBodies reads the example of the PUT and of the PATCH, each with its
// body, and builds the same URL and body again. The Token of the PUT is an RFID
// Token, so its URL has no type.
func TestSpecBodies(t *testing.T) {
	t.Parallel()

	const (
		bodyExamples = 2
		methodGroup  = 1
		addressGroup = 2
		fileGroup    = 3
	)

	spec := os.DirFS("testdata/spec")

	chapter, err := fs.ReadFile(spec, "mod_tokens.asciidoc")
	if err != nil {
		t.Fatal(err)
	}

	examples := regexp.MustCompile(
		`(PUT|PATCH) To URL: (https://\S+)\s+include::(\S+)\[]`,
	).FindAllStringSubmatch(string(chapter), allExamples)
	if len(examples) != bodyExamples {
		t.Errorf("got %d examples, want %d", len(examples), bodyExamples)
	}

	for _, example := range examples {
		body, err := fs.ReadFile(spec, example[fileGroup])
		if err != nil {
			t.Fatal(err)
		}

		checkBody(t, example[methodGroup], example[addressGroup], body)
	}
}

// checkBody checks that the request with the body is the same after it is read.
func checkBody(t *testing.T, method, address string, body []byte) {
	t.Helper()

	sent, err := url.Parse(address)
	if err != nil {
		t.Fatal(err)
	}

	endpoint, path, _ := strings.Cut(address, moduleName)

	got, err := ocpi230.ParseReceiver(method, path, nil, body)
	if err != nil {
		t.Fatalf("%s: %v", address, err)
	}

	checkSameURL(t, got, endpoint+moduleName, sent)

	if got.Method() != method || string(got.Body()) != string(body) {
		t.Errorf("got %s, %s", got.Method(), got.Body())
	}
}

// checkURL reads the example URL in text, builds it again, and returns its
// method.
func checkURL(t *testing.T, text string) string {
	t.Helper()

	want, err := url.Parse(text)
	if err != nil {
		t.Fatal(err)
	}

	endpoint, _, _ := strings.Cut(text, moduleName)
	_, path, _ := strings.Cut(want.EscapedPath(), moduleName)

	method := http.MethodGet
	if strings.HasSuffix(path, "/authorize") {
		method = http.MethodPost
	}

	got, err := ocpi230.ParseSender(method, path, want.Query(), nil)
	if err != nil {
		t.Fatalf("%s: %v", text, err)
	}

	checkSameURL(t, got, endpoint+moduleName, want)

	return got.Method()
}

// checkSameURL checks that the request has the URL want. The parameters can be
// in another order, each date gets a "Z", and a "/" at the end of the path is
// not kept.
func checkSameURL(
	t *testing.T, got ocpi230.Request, endpoint string, want *url.URL,
) {
	t.Helper()

	address, err := types.NewURL(endpoint)
	if err != nil {
		t.Fatal(err)
	}

	text, err := got.URL(address)
	if err != nil {
		t.Fatal(err)
	}

	built, err := url.Parse(text)
	if err != nil {
		t.Fatal(err)
	}

	query := want.Query()
	for _, name := range []string{"date_from", "date_to"} {
		if query.Has(name) {
			query.Set(name, strings.TrimSuffix(query.Get(name), "Z")+"Z")
		}
	}

	expected := *want
	expected.Path = strings.TrimSuffix(want.Path, "/")
	expected.RawQuery = query.Encode()
	built.RawQuery = built.Query().Encode()

	if built.String() != expected.String() {
		t.Errorf("got %s, want %s", built, &expected)
	}
}
