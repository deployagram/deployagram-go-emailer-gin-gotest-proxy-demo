package emailer_test

import (
	"net/http"
	"strings"
	"testing"
)

const validEmailJSON = `{
  "email": "eddie@eddie.com",
  "subject": "Test email subject in here",
  "body": "Simple text email body"
}`

func TestReceiveEmail(t *testing.T) {
	t.Run("acceptsAnEmailRequest", func(t *testing.T) {
		deployagram := instrumented(t, "ReceiveEmailTest")

		response := whenTheEmailIsPosted(t, deployagram.ProxyURL)

		thenTheResponseIsNoContent(t, response)
		thenTheResponseIsJSON(t, response)
	})
}

func whenTheEmailIsPosted(t *testing.T, baseURL string) *http.Response {
	t.Helper()
	return postEmail(t, baseURL, validEmailJSON)
}

func thenTheResponseIsNoContent(t *testing.T, response *http.Response) {
	t.Helper()
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", response.StatusCode)
	}
}

func thenTheResponseIsJSON(t *testing.T, response *http.Response) {
	t.Helper()
	if !strings.Contains(response.Header.Get("Content-Type"), "application/json") {
		t.Fatalf("expected a JSON content type, got %q", response.Header.Get("Content-Type"))
	}
}
