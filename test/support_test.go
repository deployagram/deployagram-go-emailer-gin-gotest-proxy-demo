package emailer_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/deployagram/deployagram-go-emailer-gin-gotest-proxy-demo/emailer"
)

const (
	appAddress = ":8080"
	emailPath  = "/Emailer/email"
)

// startEmailer runs the Emailer on port 8080 for the duration of the test.
func startEmailer(t *testing.T) string {
	t.Helper()
	app := emailer.New(appAddress)
	if err := app.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Stop() })
	return "http://localhost:8080"
}

func postEmail(t *testing.T, baseURL, body string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, baseURL+emailPath, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	return send(t, req)
}

func send(t *testing.T, req *http.Request) *http.Response {
	t.Helper()
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	return resp
}
