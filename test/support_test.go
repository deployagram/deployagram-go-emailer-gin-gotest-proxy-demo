package emailer_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/deployagram/deployagram-go-emailer-gin-gotest-proxy-demo/emailer"
	"github.com/deployagram/deployagram-go/core"
	"github.com/deployagram/deployagram-go/gotest"
)

const (
	appAddress = ":8080"
	emailPath  = "/Emailer/email"
)

// proxyConfig routes ORG_ctm_01m33xaqvq0975h46w6bb18098:DontForget -> Emailer through the Proxy. The Proxy reaches the Emailer on the host
// through host.docker.internal, because it runs in Docker.
var proxyConfig = core.Route("ORG_ctm_01m33xaqvq0975h46w6bb18098:DontForget", "Emailer", "Emailer/email", "http://host.docker.internal:8080"+emailPath)

// startEmailer runs the Emailer on port 8080 for the duration of the test.
func startEmailer(t *testing.T) {
	t.Helper()
	app := emailer.New(appAddress)
	if err := app.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Stop() })
}

// instrumented starts the Emailer, and instruments the test so its traffic goes through the Proxy.
func instrumented(t *testing.T, name string) *gotest.Suite {
	t.Helper()
	startEmailer(t)
	return gotest.Setup(t, gotest.Config{Name: name, ProxyConfig: proxyConfig})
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
