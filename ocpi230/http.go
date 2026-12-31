package ocpi230

import (
	"net/http"

	"github.com/evcorehq/ocpi230http/message"
)

// ReadSenderRequest reads an HTTP request to the Sender Interface with
// [ParseSender]. The URL of received must hold only the part after the endpoint
// URL, which [http.StripPrefix] gives.
//
// It returns the errors of ParseSender and of [message.ReadRequest], which also
// checks the query and the Content-Type. Limit the size of the body first, with
// [http.MaxBytesReader].
//
// Spec: OCPI 2.3.0 Edition 2, Tokens, Sender Interface.
//
//nolint:ireturn // The path and the method decide the type.
func ReadSenderRequest(received *http.Request) (Request, error) {
	return message.ReadRequest(
		received, ParseSender, http.MethodPost,
	)
}

// ReadReceiverRequest reads an HTTP request to the Receiver Interface with
// [ParseReceiver]. The URL of received must hold only the part after the
// endpoint URL, which [http.StripPrefix] gives.
//
// It returns the errors of ParseReceiver and of [message.ReadRequest], which
// also checks the query and the Content-Type. Limit the size of the body first,
// with [http.MaxBytesReader].
//
// Spec: OCPI 2.3.0 Edition 2, Tokens, Receiver Interface.
//
//nolint:ireturn // The method decides the type.
func ReadReceiverRequest(received *http.Request) (Request, error) {
	return message.ReadRequest(
		received, ParseReceiver, http.MethodPut, http.MethodPatch,
	)
}
