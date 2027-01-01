package ocpiserver

import (
	"cmp"
	"encoding/json"
	"net/http"
	"net/url"

	"github.com/evcorehq/ocpi/internal/messageid"
	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230http/message"
)

// maxBody is the maximum size of a request body: 1 MiB.
const maxBody = 1 << 20

// messageIDs returns the message IDs for the answer. An ID that is missing gets
// a new UUID, because the answer must have one, and comes with an error.
func messageIDs(header http.Header) (ocpi230http.MessageIDs, error) {
	ids, err := ocpi230http.ParseMessageIDs(header)
	if err == nil {
		return ids, nil
	}

	made := messageid.New()
	// Neither text is empty, so there is no error.
	ids, _ = ocpi230http.NewMessageIDs(ocpi230http.MessageIDsFields{
		RequestId: cmp.Or(header.Get("X-Request-ID"), made.RequestId()),
		CorrelationId: cmp.Or(
			header.Get("X-Correlation-ID"), made.CorrelationId(),
		),
	})

	//nolint:wrapcheck // the error names the header
	return ids, err
}

// readCredentials reads the body of a POST or a PUT.
func readCredentials(
	writer http.ResponseWriter, request *http.Request,
) (ocpi230http.Credentials, error) {
	request.Body = http.MaxBytesReader(writer, request.Body, maxBody)

	//nolint:wrapcheck // the error names the field
	return message.ReadRequest(request, parseCredentials,
		http.MethodPost, http.MethodPut)
}

func parseCredentials(
	_, _ string, _ url.Values, body json.RawMessage,
) (ocpi230http.Credentials, error) {
	decoded, err := ocpi230http.Decode[ocpi230http.Credentials](body)

	return decoded.Value, err
}
