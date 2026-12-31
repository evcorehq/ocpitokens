package ocpi230

import (
	"encoding/json"
	"net/http"
	"net/url"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230http/request"
)

const (
	// noSegments is the number of segments of the path of a list.
	noSegments = 0
	// authorizeSegments is the number of segments of the path of an
	// authorization request: the Token and authorize.
	authorizeSegments = 2
	tokenSegment      = 0
	suffixSegment     = 1
	// targetSegments is the number of segments that name a Token on the
	// Receiver Interface: the owner and the Token.
	targetSegments = request.OwnerSegments + 1
)

// ParseSender reads a request to the Sender Interface: a [GetList] or a
// [PostAuthorize].
//
// The path is the escaped part of the URL after the endpoint URL, as in
// url.URL.EscapedPath, with or without a "/" in front. The query is that of the
// URL. A GET request has no body, so its body is ignored. The body of a
// PostAuthorize is optional, so it can be empty.
//
// It returns an error that wraps:
//   - [ocpi230http.ErrUnknownRequest] if the path is not empty and is not
//     that of the authorization of a Token.
//   - [ocpi230http.ErrMethodNotAllowed] if the method is not GET for the
//     list, or not POST for the authorization.
//   - [ocpi230http.ErrInvalidJSON] if the body is not valid JSON.
//
// For any other fault it returns an error that joins one
// *types.ValidationError for each parameter and field that is wrong.
//
// Spec: OCPI 2.3.0 Edition 2, Tokens, Sender Interface.
//
//nolint:ireturn // The path and the method decide the type.
func ParseSender(
	method, path string, query url.Values, body json.RawMessage,
) (Request, error) {
	segments := request.Segments(path)

	switch {
	case len(segments) == noSegments:
		return readGetList(method, query)
	case !isAuthorize(segments):
		return nil, ocpi230http.ErrUnknownRequest
	case method != http.MethodPost:
		return nil, ocpi230http.ErrMethodNotAllowed
	default:
		found, err := readPostAuthorize(segments[tokenSegment], query, body)

		return resultOf(found, err)
	}
}

// ParseReceiver reads a request to the Receiver Interface: a [GetToken], a
// [PutToken] or a [PatchToken].
//
// The path is the escaped part of the URL after the endpoint URL, as in
// url.URL.EscapedPath, with or without a "/" in front. The query is that of the
// URL. A GET request has no body, so its body is ignored.
//
// It returns an error that wraps:
//   - [ocpi230http.ErrUnknownRequest] if the path does not have three
//     segments.
//   - [ocpi230http.ErrMethodNotAllowed] if the method is not GET, PUT or
//     PATCH.
//   - [ocpi230http.ErrInvalidJSON] if the body is not valid JSON.
//
// For any other fault it returns an error that joins one
// *types.ValidationError for each parameter and field that is wrong. A
// country_code, a party_id, a uid or a type in the body that is not the same as
// in the URL is wrong. The case of an identifier makes no difference. A URL
// without a type means RFID. The other fields of a PATCH are not checked here:
// Apply does that.
//
// Spec: OCPI 2.3.0 Edition 2, Tokens, Receiver Interface.
//
//nolint:ireturn // The method decides the type.
func ParseReceiver(
	method, path string, query url.Values, body json.RawMessage,
) (Request, error) {
	segments := request.Segments(path)
	if len(segments) != targetSegments {
		return nil, ocpi230http.ErrUnknownRequest
	}

	switch method {
	case http.MethodGet:
		found, err := readGetToken(segments, query)

		return resultOf(found, err)
	case http.MethodPut:
		found, err := readPutToken(segments, query, body)

		return resultOf(found, err)
	case http.MethodPatch:
		found, err := readPatchToken(segments, query, body)

		return resultOf(found, err)
	default:
		return nil, ocpi230http.ErrMethodNotAllowed
	}
}

// isAuthorize tells if segments, which are still escaped, are the path of the
// authorization of a Token.
func isAuthorize(segments []string) bool {
	if len(segments) != authorizeSegments {
		return false
	}

	suffix, err := url.PathUnescape(segments[suffixSegment])

	return err == nil && suffix == authorizeSegment
}

// readGetList reads a request for the list.
//
//nolint:ireturn // ParseSender returns the interface.
func readGetList(method string, query url.Values) (Request, error) {
	if method != http.MethodGet {
		return nil, ocpi230http.ErrMethodNotAllowed
	}

	page, err := ocpi230http.ParsePageRequest(query)

	return resultOf(NewGetList(page), err)
}

// resultOf returns found, or nil if there is an error.
//
//nolint:ireturn // ParseSender and ParseReceiver return the interface.
func resultOf(found Request, err error) (Request, error) {
	if err != nil {
		return nil, err
	}

	return found, nil
}
