package emailer_test

import (
	"net/http"
	"testing"
)

const malformedEmailJSON = `{"email": "eddie@eddie.com"`

func TestRejectInvalidEmailRequest(t *testing.T) {
	t.Run("rejectsAnEmailThatIsNotValidJson", func(t *testing.T) {
		deployagram := instrumented(t, "RejectInvalidEmailRequestTest")

		response := whenMalformedJSONIsPosted(t, deployagram.ProxyURL)

		thenTheResponseIsBadRequest(t, response)
	})

	t.Run("rejectsAnEmailRequestThatIsNotAPost", func(t *testing.T) {
		deployagram := instrumented(t, "RejectInvalidEmailRequestTest")

		response := whenTheEmailPathIsRequestedWithGET(t, deployagram.ProxyURL)

		thenTheResponseIsMethodNotAllowed(t, response)
	})
}

func whenMalformedJSONIsPosted(t *testing.T, baseURL string) *http.Response {
	t.Helper()
	return postEmail(t, baseURL, malformedEmailJSON)
}

func whenTheEmailPathIsRequestedWithGET(t *testing.T, baseURL string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, baseURL+emailPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	return send(t, req)
}

func thenTheResponseIsBadRequest(t *testing.T, response *http.Response) {
	t.Helper()
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", response.StatusCode)
	}
}

func thenTheResponseIsMethodNotAllowed(t *testing.T, response *http.Response) {
	t.Helper()
	if response.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", response.StatusCode)
	}
}
